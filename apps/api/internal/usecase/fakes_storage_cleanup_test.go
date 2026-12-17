package usecase_test

import (
	"context"
	"sort"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"

	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/shared/utils"
	"tiny-habit-club/api/third-party/storage"
)

// fakeOutbox is an in-memory StorageDeletionRepository. Its sweep knows no
// files or users, so the sweep itself is covered by the integration tests.
type fakeOutbox struct {
	mu   sync.Mutex
	rows map[string]*models.StorageDeletion
	next uint
}

func newFakeOutbox() *fakeOutbox { return &fakeOutbox{rows: map[string]*models.StorageDeletion{}} }

func (f *fakeOutbox) Enqueue(_ context.Context, keys []string, reason string, at time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, k := range keys {
		if _, ok := f.rows[k]; !ok {
			f.next++
			f.rows[k] = &models.StorageDeletion{ID: f.next, StorageKey: k, Reason: reason, CreatedAt: at, NextAttemptAt: at}
		}
	}
	return nil
}

func (f *fakeOutbox) ProcessDue(ctx context.Context, now time.Time, limit int,
	del func(context.Context, []string) map[string]string, backoff func(int) time.Duration) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var due []*models.StorageDeletion
	for _, r := range f.rows {
		if !r.NextAttemptAt.After(now) {
			due = append(due, r)
		}
	}
	sort.Slice(due, func(i, j int) bool { return due[i].ID < due[j].ID })
	if len(due) > limit {
		due = due[:limit]
	}
	if len(due) == 0 {
		return 0, nil
	}
	keys := make([]string, len(due))
	for i, r := range due {
		keys[i] = r.StorageKey
	}
	failed := del(ctx, keys)
	for _, r := range due {
		if reason, bad := failed[r.StorageKey]; bad {
			r.Attempts++
			r.LastError = &reason
			r.NextAttemptAt = now.Add(backoff(r.Attempts))
			continue
		}
		delete(f.rows, r.StorageKey)
	}
	return len(due), nil
}

func (f *fakeOutbox) SweepUnusedFiles(context.Context, time.Time, time.Time) (int, error) {
	return 0, nil
}

func (f *fakeOutbox) Unreferenced(_ context.Context, keys []string) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for _, k := range keys {
		if _, ok := f.rows[k]; !ok {
			out = append(out, k)
		}
	}
	return out, nil
}

func (f *fakeOutbox) Pending(_ context.Context, keys []string) ([]models.StorageDeletion, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []models.StorageDeletion
	for _, k := range keys {
		if r, ok := f.rows[k]; ok {
			out = append(out, *r)
		}
	}
	return out, nil
}

// queued lists the keys waiting for deletion, sorted.
func (f *fakeOutbox) queued() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]string, 0, len(f.rows))
	for k := range f.rows {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// runCleanup runs one round of the storage cleanup worker, as it would run
// after the request returned.
func runCleanup(t *testing.T, outbox *fakeOutbox, st storage.Storage) {
	t.Helper()
	uc := usecase.NewStorageCleanupUsecase(outbox, st, &utils.FixedClock{T: time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC)}, zap.NewNop())
	if _, err := uc.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
}
