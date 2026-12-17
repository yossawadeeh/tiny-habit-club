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

// fakeReactions is an in-memory ReactionRepository with the unique key of
// (check-in, user). Users are "name<id>" with public ID "u<id>".
type fakeReactions struct {
	mu       sync.Mutex
	nextID   uint
	rows     []*models.Reaction
	checkIns *fakeCheckIns
}

func newFakeReactions(checkIns *fakeCheckIns) *fakeReactions {
	return &fakeReactions{checkIns: checkIns}
}

func (f *fakeReactions) Find(_ context.Context, checkInID, userID uint) (*models.Reaction, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, r := range f.rows {
		if r.CheckInID == checkInID && r.UserID == userID {
			cp := *r
			return &cp, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (f *fakeReactions) Upsert(_ context.Context, r *models.Reaction) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, x := range f.rows {
		if x.CheckInID == r.CheckInID && x.UserID == r.UserID {
			x.Emoji, x.UpdatedAt = r.Emoji, r.UpdatedAt
			r.ID, r.CreatedAt = x.ID, x.CreatedAt
			return nil
		}
	}
	f.nextID++
	r.ID = f.nextID
	cp := *r
	f.rows = append(f.rows, &cp)
	return nil
}

func (f *fakeReactions) Delete(_ context.Context, checkInID, userID uint) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i, r := range f.rows {
		if r.CheckInID == checkInID && r.UserID == userID {
			f.rows = append(f.rows[:i], f.rows[i+1:]...)
			return nil
		}
	}
	return repository.ErrNotFound
}

func (f *fakeReactions) ListForCheckIns(_ context.Context, ids []uint) ([]composeModel.ReactionRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []composeModel.ReactionRow
	rows := append([]*models.Reaction(nil), f.rows...)
	sort.Slice(rows, func(i, j int) bool { return rows[i].ID < rows[j].ID })
	for _, r := range rows {
		for _, id := range ids {
			if r.CheckInID == id {
				out = append(out, composeModel.ReactionRow{CheckInID: id, UserID: r.UserID,
					PublicID: fmt.Sprintf("u%d", r.UserID), DisplayName: fmt.Sprintf("name%d", r.UserID), Emoji: r.Emoji})
			}
		}
	}
	return out, nil
}

func (f *fakeReactions) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.rows)
}

func (f *fakeReactions) byID(id uint) *models.Reaction {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, r := range f.rows {
		if r.ID == id {
			cp := *r
			return &cp
		}
	}
	return nil
}
