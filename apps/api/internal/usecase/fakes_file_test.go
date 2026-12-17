package usecase_test

import (
	"context"
	"sync"
	"time"

	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
)

// fakeFiles is an in-memory FileRepository. "Unused" asks checkIns, like the
// NOT EXISTS in the real query.
type fakeFiles struct {
	mu         sync.Mutex
	nextID     uint
	rows       map[uint]*models.File
	checkIns   *fakeCheckIns
	failCreate bool
	outbox     *fakeOutbox
}

func newFakeFiles(checkIns *fakeCheckIns) *fakeFiles {
	f := &fakeFiles{rows: map[uint]*models.File{}, checkIns: checkIns, outbox: newFakeOutbox()}
	checkIns.files = f
	return f
}

func (f *fakeFiles) Create(_ context.Context, file *models.File) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failCreate {
		return errFakeDB
	}
	f.nextID++
	file.ID = f.nextID
	cp := *file
	f.rows[file.ID] = &cp
	return nil
}

func (f *fakeFiles) FindUnused(_ context.Context, publicID string, ownerID uint, purpose string) (*models.File, error) {
	f.mu.Lock()
	var found *models.File
	for _, r := range f.rows {
		if r.PublicID == publicID && r.OwnerID == ownerID && r.Purpose == purpose {
			cp := *r
			found = &cp
		}
	}
	f.mu.Unlock()
	if found == nil || f.checkIns.usesFile(found.ID) {
		return nil, repository.ErrNotFound
	}
	return found, nil
}

func (f *fakeFiles) FindByID(_ context.Context, id uint) (*models.File, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	r, ok := f.rows[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	cp := *r
	return &cp, nil
}

func (f *fakeFiles) delete(id uint) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.rows, id)
}

func (f *fakeFiles) DeleteUnused(ctx context.Context, file *models.File, at time.Time) error {
	f.delete(file.ID)
	return f.outbox.Enqueue(ctx, []string{file.StorageKey}, models.DeletionUnusedUpload, at)
}

func (f *fakeFiles) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.rows)
}
