package usecase_test

import (
	"context"
	"fmt"
	"sort"
	"sync"

	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/models/composeModel"
)

// fakeActivities is an in-memory ActivityRepository. Items show the check-in
// as it is now in checkIns, the actor as "name<id>" with avatars[id], and
// Active from clubs.
type fakeActivities struct {
	mu       sync.Mutex
	nextID   uint
	rows     []models.Activity
	checkIns *fakeCheckIns
	clubs    *fakeClubs
	avatars  map[uint]*string
	// reactions, when set, gives reaction items their emoji.
	reactions *fakeReactions
}

func newFakeActivities(checkIns *fakeCheckIns, clubs *fakeClubs) *fakeActivities {
	return &fakeActivities{checkIns: checkIns, clubs: clubs, avatars: map[uint]*string{}}
}

func (f *fakeActivities) Create(_ context.Context, a *models.Activity) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.nextID++
	a.ID = f.nextID
	f.rows = append(f.rows, *a)
	return nil
}

func (f *fakeActivities) CheckInActivityID(_ context.Context, checkInID uint) (uint, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, a := range f.rows {
		if a.Type == models.ActivityCheckIn && a.CheckInID != nil && *a.CheckInID == checkInID {
			return a.ID, nil
		}
	}
	return 0, repository.ErrNotFound
}

func (f *fakeActivities) DeleteForCheckIn(_ context.Context, checkInID uint) (uint, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i, a := range f.rows {
		if a.Type == models.ActivityCheckIn && a.CheckInID != nil && *a.CheckInID == checkInID {
			f.rows = append(f.rows[:i], f.rows[i+1:]...)
			return a.ID, nil
		}
	}
	return 0, repository.ErrNotFound
}

func (f *fakeActivities) ReactionActivityID(_ context.Context, reactionID uint) (uint, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, a := range f.rows {
		if a.Type == models.ActivityReaction && a.ReactionID != nil && *a.ReactionID == reactionID {
			return a.ID, nil
		}
	}
	return 0, repository.ErrNotFound
}

func (f *fakeActivities) DeleteForReaction(_ context.Context, reactionID uint) (uint, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i, a := range f.rows {
		if a.Type == models.ActivityReaction && a.ReactionID != nil && *a.ReactionID == reactionID {
			f.rows = append(f.rows[:i], f.rows[i+1:]...)
			return a.ID, nil
		}
	}
	return 0, repository.ErrNotFound
}

func (f *fakeActivities) List(ctx context.Context, clubID, before uint, limit int) ([]composeModel.ActivityItem, error) {
	f.mu.Lock()
	rows := append([]models.Activity(nil), f.rows...)
	f.mu.Unlock()
	sort.Slice(rows, func(i, j int) bool { return rows[i].ID > rows[j].ID })
	var out []composeModel.ActivityItem
	for _, a := range rows {
		if a.ClubID != clubID || (before > 0 && a.ID >= before) || len(out) == limit {
			continue
		}
		out = append(out, f.item(ctx, a))
	}
	return out, nil
}

func (f *fakeActivities) Find(ctx context.Context, clubID, id uint) (*composeModel.ActivityItem, error) {
	f.mu.Lock()
	rows := append([]models.Activity(nil), f.rows...)
	f.mu.Unlock()
	for _, a := range rows {
		if a.ClubID == clubID && a.ID == id {
			it := f.item(ctx, a)
			return &it, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (f *fakeActivities) item(ctx context.Context, a models.Activity) composeModel.ActivityItem {
	active, _ := f.clubs.IsActiveMember(ctx, a.ClubID, a.ActorID)
	it := composeModel.ActivityItem{Activity: a, Actor: composeModel.ActivityActor{
		UserID: a.ActorID, PublicID: fmt.Sprintf("u%d", a.ActorID), DisplayName: fmt.Sprintf("name%d", a.ActorID),
		AvatarKey: f.avatars[a.ActorID], Active: active,
	}}
	if a.CheckInID != nil {
		f.checkIns.mu.Lock()
		for _, c := range f.checkIns.rows {
			if c.ID != *a.CheckInID {
				continue
			}
			cp := *c
			if a.Type == models.ActivityReaction {
				it.Reaction = &composeModel.ActivityReaction{CheckInPublicID: c.PublicID, OwnerUserID: c.UserID,
					OwnerPublicID: fmt.Sprintf("u%d", c.UserID), OwnerName: fmt.Sprintf("name%d", c.UserID)}
			} else {
				it.CheckIn = &cp
			}
		}
		f.checkIns.mu.Unlock()
	}
	if it.Reaction != nil && f.reactions != nil && a.ReactionID != nil {
		if r := f.reactions.byID(*a.ReactionID); r != nil {
			it.Reaction.Emoji = r.Emoji
		}
	}
	return it
}

func (f *fakeActivities) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.rows)
}

func strPtr(s string) *string { return &s }
