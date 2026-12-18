//go:build integration

package usecase_test

import (
	"context"
	"testing"
	"time"

	"go.uber.org/zap"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/infrastructure/database"
	"tiny-habit-club/api/internal/repo"
	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/shared/utils"
	"tiny-habit-club/api/third-party/storage"
)

func openPostgresAndMinIO(t *testing.T) (*repo.DB, storage.Storage) {
	t.Helper()
	cfg, err := config.NewConfig()
	if err != nil {
		t.Fatal(err)
	}
	if err := database.Migrate(cfg, "up"); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	db, err := database.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() }) // else every test leaks a pool
	if cfg.Storage.Endpoint == "" {
		t.Fatal("STORAGE_ENDPOINT is empty: integration tests need MinIO from docker compose")
	}
	st, err := storage.NewS3Storage(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return db, st
}

func exists(t *testing.T, st storage.Storage, key string) bool {
	t.Helper()
	objects, err := st.List(context.Background(), key)
	if err != nil {
		t.Fatal(err)
	}
	return len(objects) == 1
}

// failOnce fails DeleteMany for every key the first time, like a storage outage.
type failOnce struct {
	storage.Storage
	failed bool
}

func (f *failOnce) DeleteMany(ctx context.Context, keys []string) ([]storage.DeleteFailure, error) {
	if !f.failed {
		f.failed = true
		out := make([]storage.DeleteFailure, len(keys))
		for i, k := range keys {
			out[i] = storage.DeleteFailure{Key: k, Reason: "ServiceUnavailable: down"}
		}
		return out, nil
	}
	return f.Storage.DeleteMany(ctx, keys)
}

// The worker deletes a queued object for real, and retries after an outage
// until it succeeds (task 032 AC1–AC2). Rows are queued in 2000 and the clock
// runs in 2001 so rows of other tests are not taken.
func TestWorkerDeletesQueuedObjectsAndRetriesAfterAnOutage(t *testing.T) {
	db, st := openPostgresAndMinIO(t)
	outbox := repository.NewStorageDeletionRepository(db)
	lockOutbox(t, db)
	ctx := context.Background()
	key := "it-cleanup/" + utils.NewPublicID() + ".jpg"
	t.Cleanup(func() {
		db.Gorm().Exec("DELETE FROM storage_deletions WHERE storage_key = ?", key)
		_ = st.Delete(context.Background(), key)
	})
	if err := st.Put(ctx, key, []byte("x"), "image/jpeg"); err != nil {
		t.Fatal(err)
	}
	if err := outbox.Enqueue(ctx, []string{key}, models.DeletionClubDeleted, time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	clock := &utils.FixedClock{T: time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)}
	worker := usecase.NewStorageCleanupUsecase(outbox, &failOnce{Storage: st}, clock, zap.NewNop())

	if _, err := worker.RunOnce(ctx); err != nil {
		t.Fatal(err)
	}
	rows, _ := outbox.Pending(ctx, []string{key})
	if len(rows) != 1 || rows[0].Attempts != 1 || !exists(t, st, key) {
		t.Fatalf("after the outage: rows=%+v, want it queued with attempts 1 and the object kept", rows)
	}

	clock.Advance(usecase.CleanupBackoff(1))
	if _, err := worker.RunOnce(ctx); err != nil {
		t.Fatal(err)
	}
	if rows, _ := outbox.Pending(ctx, []string{key}); len(rows) != 0 || exists(t, st, key) {
		t.Fatalf("after the retry: rows=%+v exists=%v, want both gone", rows, exists(t, st, key))
	}
}

// An object no row refers to is queued once it is older than a day; a fresh
// one and one a files row uses are left alone (task 032 AC3).
func TestSweepQueuesOnlyOldObjectsNoRowRefersTo(t *testing.T) {
	db, st := openPostgresAndMinIO(t)
	outbox := repository.NewStorageDeletionRepository(db)
	users := repository.NewUserRepository(db)
	files := repository.NewFileRepository(db)
	ctx := context.Background()
	prefix := "it-sweep-" + utils.NewPublicID() + "/"
	stray, used := prefix+"stray.jpg", prefix+"used.jpg"
	owner := &models.User{PublicID: utils.NewPublicID(), Email: "sweep-" + utils.NewPublicID() + "@x.com", PasswordHash: "x",
		DisplayName: "t", PasswordChangedAt: time.Now(), CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if err := users.Create(ctx, owner); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Gorm().Exec("DELETE FROM storage_deletions WHERE storage_key IN ?", []string{stray, used})
		db.Gorm().Exec("DELETE FROM files WHERE owner_id = ?", owner.ID)
		db.Gorm().Delete(&models.User{}, owner.ID)
		_, _ = st.DeleteMany(context.Background(), []string{stray, used})
	})
	for _, k := range []string{stray, used} {
		if err := st.Put(ctx, k, []byte("x"), "image/jpeg"); err != nil {
			t.Fatal(err)
		}
	}
	if err := files.Create(ctx, &models.File{PublicID: utils.NewPublicID(), OwnerID: owner.ID, Purpose: models.FilePurposeCheckIn,
		StorageKey: used, ContentType: "image/jpeg", SizeBytes: 1, Width: 1, Height: 1, CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	clock := &utils.FixedClock{T: time.Now()}
	worker := usecase.NewStorageCleanupUsecase(outbox, st, clock, zap.NewNop())
	usecase.SetSweepPrefixes(worker, []string{prefix})

	if err := usecase.SweepObjects(ctx, worker); err != nil {
		t.Fatal(err)
	}
	if rows, _ := outbox.Pending(ctx, []string{stray, used}); len(rows) != 0 {
		t.Fatalf("fresh objects queued: %+v", rows)
	}

	clock.Advance(25 * time.Hour)
	if err := usecase.SweepObjects(ctx, worker); err != nil {
		t.Fatal(err)
	}
	rows, _ := outbox.Pending(ctx, []string{stray, used})
	if len(rows) != 1 || rows[0].StorageKey != stray || rows[0].Reason != models.DeletionOrphanObject {
		t.Fatalf("queued = %+v, want only the stray object", rows)
	}
}
