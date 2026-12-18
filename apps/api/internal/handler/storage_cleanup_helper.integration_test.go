//go:build integration

package handler_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/infrastructure/database"
	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/shared/utils"
	"tiny-habit-club/api/third-party/storage"
)

// runCleanupFor checks that the objects behind urls are queued for deletion,
// then runs one round of the real storage cleanup worker on those rows only
// (task 032). The outbox is shared with tests of other packages running at
// the same time, so the rows are moved to 1990 and the worker runs then.
func runCleanupFor(t *testing.T, urls ...string) {
	t.Helper()
	cfg, err := config.NewConfig()
	if err != nil {
		t.Fatal(err)
	}
	db, err := database.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() }) // else every test leaks a pool
	st, err := storage.NewS3Storage(cfg)
	if err != nil {
		t.Fatal(err)
	}
	lockOutbox(t, db) // held until the test ends
	var rows []models.StorageDeletion
	if err := db.Gorm().Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	var ids []uint
	for _, u := range urls {
		found := false
		for _, r := range rows {
			if strings.Contains(u, "/"+r.StorageKey+"?") {
				ids, found = append(ids, r.ID), true
			}
		}
		if !found {
			t.Fatalf("object of %s is not queued for deletion", u)
		}
	}
	then := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := db.Gorm().Model(&models.StorageDeletion{}).Where("id IN ?", ids).Update("next_attempt_at", then).Error; err != nil {
		t.Fatal(err)
	}
	worker := usecase.NewStorageCleanupUsecase(repository.NewStorageDeletionRepository(db), st, &utils.FixedClock{T: then}, zap.NewNop())
	if _, err := worker.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
}
