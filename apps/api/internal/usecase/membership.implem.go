package usecase

import (
	"context"
	"errors"
	"time"

	"go.uber.org/zap"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/models/composeModel"
	apperror "tiny-habit-club/api/shared/error"
	"tiny-habit-club/api/shared/events"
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
	acts    repository.ActivityRepository
	storage storage.Storage
	clock   utils.Clock
	cfg     *config.Config
	log     *zap.Logger
	stream  *ClubEventLog
	access  *events.ClubAccess
}

// NewMembershipUsecase returns the MembershipUsecase. Leaving and removing
// log member.left / member.removed for the club's streams (task 049) and add
// their feed item in the same transaction (task 022); every change that ends
// access publishes on access after the commit, so open real-time connections
// close at once (RT-S5).
func NewMembershipUsecase(cfg *config.Config, clubs repository.ClubRepository, members repository.MembershipRepository,
	acts repository.ActivityRepository, st storage.Storage, clock utils.Clock, log *zap.Logger, stream *ClubEventLog,
	access *events.ClubAccess) MembershipUsecase {
	return &membershipUsecase{clubs: clubs, members: members, acts: acts, storage: st, clock: clock, cfg: cfg, log: log,
		stream: stream, access: access}
}

// endMembership ends userID's membership through change, adds the feed item
// of activityType (about userID) and logs streamType for the club's other
// streams, and cuts userID's own connections off first.
func (u *membershipUsecase) endMembership(ctx context.Context, clubID, userID uint, activityType, streamType string,
	reason events.RevokeReason, change func(ctx context.Context, at time.Time) error) error {
	// One instant for left_at and the feed item.
	now := u.clock.Now()
	return u.stream.Record(ctx, clubID, func(ctx context.Context) (*StreamChange, error) {
		if err := change(ctx, now); err != nil {
			return nil, err
		}
		c, err := addActivity(ctx, u.acts, clubID, userID, activityType, streamType, nil, now)
		if err != nil {
			return nil, err
		}
		c.AfterCommit = func() {
			u.access.PublishMembershipRevoked(events.MembershipRevoked{ClubID: clubID, UserID: userID, Reason: reason})
		}
		return c, nil
	})
}

func (u *membershipUsecase) Leave(ctx context.Context, userID uint, clubPublicID string) error {
	club, err := u.memberClub(ctx, userID, clubPublicID)
	if err != nil {
		return err
	}
	if club.Role == models.RoleOwner {
		return ErrClubOwnerCannotLeave
	}
	err = u.endMembership(ctx, club.Club.ID, userID, models.ActivityMemberLeft, models.StreamMemberLeft, events.RevokeLeft, func(ctx context.Context, at time.Time) error {
		return u.members.Leave(ctx, club.Club.ID, userID, at)
	})
	if errors.Is(err, repository.ErrNotFound) || // left in another tab a moment ago
		errors.Is(err, repository.ErrClubGone) { // or the club was deleted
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
	err = u.endMembership(ctx, club.Club.ID, target.UserID, models.ActivityMemberRemoved, models.StreamMemberRemoved, events.RevokeRemoved, func(ctx context.Context, at time.Time) error {
		return u.members.Remove(ctx, club.Club.ID, target.UserID, at, token)
	})
	if errors.Is(err, repository.ErrNotFound) { // left a moment ago
		return nil, ErrMemberNotFound
	}
	if errors.Is(err, repository.ErrClubGone) { // deleted a moment ago
		return nil, ErrClubNotFound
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
	// The photos are queued in the same transaction and deleted by the
	// storage cleanup worker, even across a restart (E21, task 032).
	err = u.members.DeleteClub(ctx, club.Club.ID, u.clock.Now())
	if errors.Is(err, repository.ErrNotFound) { // deleted in another tab a moment ago
		return ErrClubNotFound
	}
	if err != nil {
		return apperror.Internal(err)
	}
	// Not through the stream log: the club's log was deleted with it.
	u.access.PublishClubDeleted(events.ClubDeleted{ClubID: club.Club.ID})
	return nil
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
