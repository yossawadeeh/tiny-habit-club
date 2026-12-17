package usecase

import (
	"context"
	"errors"
	"strconv"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models/composeModel"
	apperror "tiny-habit-club/api/shared/error"
	"tiny-habit-club/api/shared/utils"
	"tiny-habit-club/api/third-party/storage"
)

var (
	ErrActivityCursorInvalid = apperror.BadRequest("ACTIVITY_CURSOR_INVALID", "โหลดรายการเก่ากว่าไม่ได้ กรุณาลองใหม่")
	ErrActivityNotFound      = apperror.NotFound("ACTIVITY_NOT_FOUND", "ไม่พบรายการนี้")
)

type activityUsecase struct {
	cfg        *config.Config
	clubs      repository.ClubRepository
	activities repository.ActivityRepository
	storage    storage.Storage
	clock      utils.Clock
}

// NewActivityUsecase returns the ActivityUsecase.
func NewActivityUsecase(cfg *config.Config, clubs repository.ClubRepository, activities repository.ActivityRepository,
	st storage.Storage, clock utils.Clock) ActivityUsecase {
	return &activityUsecase{cfg: cfg, clubs: clubs, activities: activities, storage: st, clock: clock}
}

func (u *activityUsecase) List(ctx context.Context, userID uint, clubPublicID, before string) (*ActivityPage, error) {
	clubID, err := u.memberClubID(ctx, userID, clubPublicID)
	if err != nil {
		return nil, err
	}
	var cursor uint
	if before != "" {
		if cursor = parseActivityID(before); cursor == 0 {
			return nil, ErrActivityCursorInvalid
		}
	}
	// One more than a page tells whether an older page exists.
	items, err := u.activities.List(ctx, clubID, cursor, ActivityPageSize+1)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	page := &ActivityPage{}
	if len(items) > ActivityPageSize {
		items = items[:ActivityPageSize]
		page.NextBefore = items[len(items)-1].Activity.ID
	}
	if page.Items, err = u.views(ctx, userID, items); err != nil {
		return nil, err
	}
	return page, nil
}

func (u *activityUsecase) Get(ctx context.Context, userID uint, clubPublicID, activityID string) (*ActivityView, error) {
	clubID, err := u.memberClubID(ctx, userID, clubPublicID)
	if err != nil {
		return nil, err
	}
	id := parseActivityID(activityID)
	if id == 0 {
		return nil, ErrActivityNotFound
	}
	item, err := u.activities.Find(ctx, clubID, id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrActivityNotFound
	}
	if err != nil {
		return nil, apperror.Internal(err)
	}
	views, err := u.views(ctx, userID, []composeModel.ActivityItem{*item})
	if err != nil {
		return nil, err
	}
	return &views[0], nil
}

// views adds what the viewer sees: me or not, left or not, and the actor's
// picture (one presigned URL per actor).
func (u *activityUsecase) views(ctx context.Context, userID uint, items []composeModel.ActivityItem) ([]ActivityView, error) {
	urls := map[string]*string{}
	out := make([]ActivityView, 0, len(items))
	for _, it := range items {
		v := ActivityView{Item: it, IsMe: it.Actor.UserID == userID, HasLeft: !it.Actor.Active}
		if key := it.Actor.AvatarKey; key != nil {
			url, ok := urls[*key]
			if !ok {
				s, err := u.storage.PresignGet(ctx, *key, AvatarURLTTL)
				if err != nil {
					return nil, apperror.Internal(err)
				}
				url = &s
				urls[*key] = url
			}
			v.AvatarURL = url
		}
		out = append(out, v)
	}
	return out, nil
}

// memberClubID is the club's id if userID is an active member (CLUB_NOT_FOUND otherwise).
func (u *activityUsecase) memberClubID(ctx context.Context, userID uint, clubPublicID string) (uint, error) {
	club, err := u.clubs.FindForMember(ctx, clubPublicID, userID, utils.Today(u.clock, u.cfg.Location))
	if errors.Is(err, repository.ErrNotFound) {
		return 0, ErrClubNotFound
	}
	if err != nil {
		return 0, apperror.Internal(err)
	}
	return club.Club.ID, nil
}

// parseActivityID reads an item id; 0 if it is not a positive integer.
func parseActivityID(s string) uint {
	n, err := strconv.ParseUint(s, 10, 63)
	if err != nil {
		return 0
	}
	return uint(n)
}
