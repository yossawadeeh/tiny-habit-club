package usecase

import (
	"context"
	"errors"
	"strconv"

	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models/composeModel"
	apperror "tiny-habit-club/api/shared/error"
	"tiny-habit-club/api/third-party/storage"
)

var (
	ErrActivityCursorInvalid = apperror.BadRequest("ACTIVITY_CURSOR_INVALID", "โหลดรายการเก่ากว่าไม่ได้ กรุณาลองใหม่")
	ErrActivityNotFound      = apperror.NotFound("ACTIVITY_NOT_FOUND", "ไม่พบรายการนี้")
)

type activityUsecase struct {
	clubs      repository.ClubRepository
	activities repository.ActivityRepository
	reactions  repository.ReactionRepository
	storage    storage.Storage
}

// NewActivityUsecase returns the ActivityUsecase.
func NewActivityUsecase(clubs repository.ClubRepository, activities repository.ActivityRepository,
	reactions repository.ReactionRepository, st storage.Storage) ActivityUsecase {
	return &activityUsecase{clubs: clubs, activities: activities, reactions: reactions, storage: st}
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

// views adds what the viewer sees: me or not, left or not, the actor's
// picture (one presigned URL per actor) and the reactions of check-in items
// (one query for the whole page).
func (u *activityUsecase) views(ctx context.Context, userID uint, items []composeModel.ActivityItem) ([]ActivityView, error) {
	var checkInIDs []uint
	for _, it := range items {
		if it.CheckIn != nil {
			checkInIDs = append(checkInIDs, it.CheckIn.ID)
		}
	}
	rows, err := u.reactions.ListForCheckIns(ctx, checkInIDs)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	byCheckIn := map[uint][]composeModel.ReactionRow{}
	for _, r := range rows {
		byCheckIn[r.CheckInID] = append(byCheckIn[r.CheckInID], r)
	}
	urls := map[string]*string{}
	out := make([]ActivityView, 0, len(items))
	for _, it := range items {
		v := ActivityView{Item: it, IsMe: it.Actor.UserID == userID, HasLeft: !it.Actor.Active}
		v.OwnerIsMe = it.Reaction != nil && it.Reaction.OwnerUserID == userID
		if it.CheckIn != nil {
			v.Reactions = SummarizeReactions(byCheckIn[it.CheckIn.ID], userID)
		}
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
	id, err := u.clubs.MemberClubID(ctx, clubPublicID, userID)
	if errors.Is(err, repository.ErrNotFound) {
		return 0, ErrClubNotFound
	}
	if err != nil {
		return 0, apperror.Internal(err)
	}
	return id, nil
}

// parseActivityID reads an item id; 0 if it is not a positive integer.
func parseActivityID(s string) uint {
	n, err := strconv.ParseUint(s, 10, 63)
	if err != nil {
		return 0
	}
	return uint(n)
}
