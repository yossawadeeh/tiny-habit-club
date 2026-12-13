package usecase_test

import (
	"context"
	"sync"
	"time"

	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
)

// fakeCheckIns is an in-memory CheckInRepository.
type fakeCheckIns struct {
	mu     sync.Mutex
	nextID uint
	rows   []*models.CheckIn
}

func newFakeCheckIns() *fakeCheckIns { return &fakeCheckIns{} }

func sameDay(a, b time.Time) bool { return a.Format("2006-01-02") == b.Format("2006-01-02") }

func (f *fakeCheckIns) CreateOnce(_ context.Context, c *models.CheckIn) (*models.CheckIn, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, r := range f.rows {
		if r.ClubID == c.ClubID && r.UserID == c.UserID && sameDay(r.CheckDate, c.CheckDate) {
			cp := *r
			return &cp, false, nil
		}
	}
	f.nextID++
	c.ID = f.nextID
	cp := *c
	f.rows = append(f.rows, &cp)
	return c, true, nil
}

func (f *fakeCheckIns) FindOnDate(_ context.Context, clubID, userID uint, day time.Time) (*models.CheckIn, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, r := range f.rows {
		if r.ClubID == clubID && r.UserID == userID && sameDay(r.CheckDate, day) {
			cp := *r
			return &cp, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (f *fakeCheckIns) FindInClub(_ context.Context, clubID uint, publicID string) (*models.CheckIn, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, r := range f.rows {
		if r.ClubID == clubID && r.PublicID == publicID {
			cp := *r
			return &cp, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (f *fakeCheckIns) UpdateMessage(_ context.Context, id uint, message *string, editedAt time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, r := range f.rows {
		if r.ID == id {
			r.Message, r.EditedAt = message, &editedAt
		}
	}
	return nil
}

func (f *fakeCheckIns) Delete(_ context.Context, id uint) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	kept := f.rows[:0]
	for _, r := range f.rows {
		if r.ID != id {
			kept = append(kept, r)
		}
	}
	f.rows = kept
	return nil
}

func (f *fakeCheckIns) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.rows)
}
