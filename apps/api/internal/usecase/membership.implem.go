package usecase

import (
	"context"
	"errors"
	"sync"
	"time"

	"go.uber.org/zap"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/models/composeModel"
	apperror "tiny-habit-club/api/shared/error"
	"tiny-habit-club/api/shared/utils"
	"tiny-habit-club/api/third-party/storage"
)

var (
	ErrClubOwnerCannotLeave = apperror.Forbidden("CLUB_OWNER_CANNOT_LEAVE",
		"เจ้าของ Club ออกจาก Club ไม่ได้ ถ้าไม่อยากอยู่ต่อ ให้ลบ Club แทน")
	ErrCannotRemoveOwner      = apperror.Forbidden("CLUB_CANNOT_REMOVE_OWNER", "ลบเจ้าของ Club ออกไม่ได้")
	ErrMemberNotFound         = apperror.NotFound("MEMBER_NOT_FOUND", "ไม่พบสมาชิกคนนี้ใน Club")
	ErrClubDeleteNameMismatch = apperror.BadRequest("CLUB_DELETE_NAME_MISMATCH",
		"ชื่อ Club ไม่ตรง พิมพ์ชื่อ Club ให้ตรงทุกตัวอักษรเพื่อยืนยัน")
)

type membershipUsecase struct {
	clubs   repository.ClubRepository
	members repository.MembershipRepository
	storage storage.Storage
	clock   utils.Clock
	cfg     *config.Config
	log     *zap.Logger
	cleanup sync.WaitGroup // photo deletions still running after DeleteClub returned
}

// storageCleanupTimeout bounds the photo deletion that outlives a DeleteClub request.
const storageCleanupTimeout = 2 * time.Minute

// NewMembershipUsecase returns the MembershipUsecase.
func NewMembershipUsecase(cfg *config.Config, clubs repository.ClubRepository, members repository.MembershipRepository,
	st storage.Storage, clock utils.Clock, log *zap.Logger) MembershipUsecase {
	return &membershipUsecase{clubs: clubs, members: members, storage: st, clock: clock, cfg: cfg, log: log}
}

func (u *membershipUsecase) Leave(ctx context.Context, userID uint, clubPublicID string) error {
	club, err := u.memberClub(ctx, userID, clubPublicID)
	if err != nil {
		return err
	}
	if club.Role == models.RoleOwner {
		return ErrClubOwnerCannotLeave
	}
	err = u.members.Leave(ctx, club.Club.ID, userID, u.clock.Now())
	if errors.Is(err, repository.ErrNotFound) { // left in another tab a moment ago
		return ErrClubNotFound
	}
	if err != nil {
		return apperror.Internal(err)
	}
	return nil
}

func (u *membershipUsecase) ListMembers(ctx context.Context, userID uint, clubPublicID string) ([]MemberView, error) {
	club, err := u.memberClub(ctx, userID, clubPublicID)
	if err != nil {
		return nil, err
	}
	list, err := u.members.ListActive(ctx, club.Club.ID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	out := make([]MemberView, 0, len(list))
	for _, m := range list {
		v := MemberView{Member: m, JoinedOn: utils.DateIn(m.JoinedAt, u.cfg.Location), IsMe: m.UserID == userID}
		if m.AvatarKey != nil {
			url, err := u.storage.PresignGet(ctx, *m.AvatarKey, AvatarURLTTL)
			if err != nil {
				return nil, apperror.Internal(err)
			}
			v.AvatarURL = &url
		}
		out = append(out, v)
	}
	return out, nil
}

func (u *membershipUsecase) Remove(ctx context.Context, userID uint, clubPublicID, memberPublicID string, resetInvite bool) (*composeModel.ClubSummary, error) {
	club, err := u.memberClub(ctx, userID, clubPublicID)
	if err != nil {
		return nil, err
	}
	if club.Role != models.RoleOwner {
		return nil, ErrClubOwnerOnly
	}
	target, err := u.members.FindActive(ctx, club.Club.ID, memberPublicID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrMemberNotFound
	}
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if target.Role == models.RoleOwner || target.UserID == userID {
		return nil, ErrCannotRemoveOwner
	}
	token := ""
	if resetInvite {
		if token, err = newInviteToken(); err != nil {
			return nil, apperror.Internal(err)
		}
	}
	err = u.members.Remove(ctx, club.Club.ID, target.UserID, u.clock.Now(), token)
	if errors.Is(err, repository.ErrNotFound) { // left a moment ago
		return nil, ErrMemberNotFound
	}
	if err != nil {
		return nil, apperror.Internal(err)
	}
	// Re-read after the commit: if this fails the client gets 500 although the
	// removal succeeded; a retry then answers MEMBER_NOT_FOUND and the list reloads.
	return u.memberClub(ctx, userID, clubPublicID)
}

func (u *membershipUsecase) DeleteClub(ctx context.Context, userID uint, clubPublicID, typedName string) error {
	club, err := u.memberClub(ctx, userID, clubPublicID)
	if err != nil {
		return err
	}
	if club.Role != models.RoleOwner {
		return ErrClubOwnerOnly
	}
	if utils.TrimText(typedName) != club.Club.Name {
		return ErrClubDeleteNameMismatch
	}
	keys, err := u.members.DeleteClub(ctx, club.Club.ID)
	if errors.Is(err, repository.ErrNotFound) { // deleted in another tab a moment ago
		return ErrClubNotFound
	}
	if err != nil {
		return apperror.Internal(err)
	}
	u.deletePhotos(ctx, club.Club.PublicID, keys)
	return nil
}

// deletePhotos removes the deleted club's photos from storage (E21). The rows
// are already gone, so storage comes last: a failure leaves an orphan object,
// never a check-in without its photo. It runs in the background, detached from
// the request, so the owner closing the tab or the client giving up can't stop
// it half way. A failed key is logged as "orphan storage object" (issue 032).
func (u *membershipUsecase) deletePhotos(ctx context.Context, clubPublicID string, keys []string) {
	if len(keys) == 0 {
		return
	}
	u.cleanup.Add(1)
	go func() {
		defer u.cleanup.Done()
		// Nothing recovers panics outside the request: one here would stop the API.
		defer func() {
			if r := recover(); r != nil {
				u.log.Error("photo cleanup panicked", zap.String("club", clubPublicID), zap.Any("panic", r))
			}
		}()
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), storageCleanupTimeout)
		defer cancel()
		failed, _ := u.storage.DeleteMany(ctx, keys) // every failure is in failed, with its reason
		for _, f := range failed {
			u.log.Warn("orphan storage object", zap.String("club", clubPublicID), zap.String("key", f.Key), zap.String("reason", f.Reason))
		}
	}()
}

// memberClub returns the club if userID is an active member (CLUB_NOT_FOUND otherwise).
func (u *membershipUsecase) memberClub(ctx context.Context, userID uint, clubPublicID string) (*composeModel.ClubSummary, error) {
	club, err := u.clubs.FindForMember(ctx, clubPublicID, userID, utils.Today(u.clock, u.cfg.Location))
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrClubNotFound
	}
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return club, nil
}
