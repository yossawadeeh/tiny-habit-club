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
	files  *fakeFiles // set by newFakeFiles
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
	for _, r := range f.rows {
		if c.FileID != nil && r.FileID != nil && *r.FileID == *c.FileID {
			return nil, false, repository.ErrDuplicate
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

func (f *fakeCheckIns) Delete(ctx context.Context, c *models.CheckIn, at time.Time) error {
	f.mu.Lock()
	kept := f.rows[:0]
	for _, r := range f.rows {
		if r.ID != c.ID {
			kept = append(kept, r)
		}
	}
	f.rows = kept
	f.mu.Unlock()
	if c.FileID == nil {
		return nil
	}
	file, err := f.files.FindByID(ctx, *c.FileID)
	if err != nil {
		return err
	}
	f.files.delete(file.ID)
	return f.files.outbox.Enqueue(ctx, []string{file.StorageKey}, models.DeletionCheckInCancelled, at)
}

func (f *fakeCheckIns) usesFile(fileID uint) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, r := range f.rows {
		if r.FileID != nil && *r.FileID == fileID {
			return true
		}
	}
	return false
}

func (f *fakeCheckIns) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.rows)
}
