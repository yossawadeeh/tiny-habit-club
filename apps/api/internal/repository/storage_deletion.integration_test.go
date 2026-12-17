//go:build integration

package repository_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/shared/utils"
)

// Rows in these tests are due in the year 2000, and ProcessDue runs "now" in
// 2001, so rows other tests queue (2026 onwards) are never taken.
var (
	outboxQueued = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	outboxNow    = time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)
)

func outboxKeys(n int) []string {
	keys := make([]string, n)
	for i := range keys {
		keys[i] = "it-outbox/" + utils.NewPublicID() + ".jpg"
	}
	return keys
}

func TestOutboxRetriesAFailedKeyWithBackoff(t *testing.T) {
	db := openMigratedDB(t)
	outbox := repository.NewStorageDeletionRepository(db)
	lockOutbox(t, db)
	ctx := context.Background()
	keys := outboxKeys(2)
	t.Cleanup(func() { db.Gorm().Exec("DELETE FROM storage_deletions WHERE storage_key IN ?", keys) })
	if err := outbox.Enqueue(ctx, keys, models.DeletionCheckInCancelled, outboxQueued); err != nil {
		t.Fatal(err)
	}
	if err := outbox.Enqueue(ctx, keys[:1], models.DeletionOrphanObject, outboxQueued); err != nil {
		t.Fatalf("queueing a key twice must be fine: %v", err)
	}

	var seen []string
	n, err := outbox.ProcessDue(ctx, outboxNow, 10, func(_ context.Context, ks []string) map[string]string {
		seen = append(seen, ks...)
		return map[string]string{keys[1]: "storage down"}
	}, func(int) time.Duration { return time.Hour })
	if err != nil || n != 2 || len(seen) != 2 {
		t.Fatalf("handled %d (%v), saw %v", n, err, seen)
	}
	rows, _ := outbox.Pending(ctx, keys)
	if len(rows) != 1 || rows[0].StorageKey != keys[1] || rows[0].Attempts != 1 ||
		rows[0].LastError == nil || *rows[0].LastError != "storage down" || !rows[0].NextAttemptAt.Equal(outboxNow.Add(time.Hour)) {
		t.Fatalf("after a failure = %+v, want only the failed key, attempts 1, retry in an hour", rows)
	}

	ok := func(context.Context, []string) map[string]string { return nil }
	if n, _ := outbox.ProcessDue(ctx, outboxNow, 10, ok, nil); n != 0 {
		t.Fatalf("took %d rows before the backoff passed", n)
	}
	if n, _ := outbox.ProcessDue(ctx, outboxNow.Add(time.Hour), 10, ok, nil); n < 1 {
		t.Fatal("the retry was not taken after the backoff")
	}
	if rows, _ := outbox.Pending(ctx, keys); len(rows) != 0 {
		t.Fatalf("rows left after success: %+v", rows)
	}
}

func TestTwoWorkersNeverTakeTheSameRow(t *testing.T) {
	db := openMigratedDB(t)
	outbox := repository.NewStorageDeletionRepository(db)
	lockOutbox(t, db)
	ctx := context.Background()
	keys := outboxKeys(4)
	t.Cleanup(func() { db.Gorm().Exec("DELETE FROM storage_deletions WHERE storage_key IN ?", keys) })
	if err := outbox.Enqueue(ctx, keys, models.DeletionClubDeleted, outboxQueued); err != nil {
		t.Fatal(err)
	}

	firstHolds, release := make(chan struct{}), make(chan struct{})
	var mu sync.Mutex
	taken := map[string]int{}
	record := func(ks []string) {
		mu.Lock()
		defer mu.Unlock()
		for _, k := range ks {
			taken[k]++
		}
	}
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		_, _ = outbox.ProcessDue(ctx, outboxNow, 2, func(_ context.Context, ks []string) map[string]string {
			record(ks)
			close(firstHolds)
			<-release // keep the rows locked while the second worker runs
			return nil
		}, nil)
	}()
	<-firstHolds
	n, err := outbox.ProcessDue(ctx, outboxNow, 10, func(_ context.Context, ks []string) map[string]string {
		record(ks)
		return nil
	}, nil)
	close(release)
	wg.Wait()
	if err != nil || n < 2 {
		t.Fatalf("second worker took %d (%v), want the 2 rows the first did not lock", n, err)
	}
	for _, k := range keys {
		if taken[k] != 1 {
			t.Fatalf("key %s taken %d times, want exactly once (SKIP LOCKED)", k, taken[k])
		}
	}
}

func TestSweepQueuesOnlyOldUnusedFilesAndUnreferencedKeys(t *testing.T) {
	db := openMigratedDB(t)
	users := repository.NewUserRepository(db)
	clubs := repository.NewClubRepository(db)
	files := repository.NewFileRepository(db)
	checkIns := repository.NewCheckInRepository(db)
	outbox := repository.NewStorageDeletionRepository(db)
	lockOutbox(t, db) // queues a row due in 2001, when workers of other tests run
	ctx := context.Background()
	owner := newUser("sweep-" + utils.NewPublicID() + "@x.com")
	if err := users.Create(ctx, owner); err != nil {
		t.Fatal(err)
	}
	var all []string
	t.Cleanup(func() {
		db.Gorm().Exec("DELETE FROM storage_deletions WHERE storage_key IN ?", all)
		db.Gorm().Exec("DELETE FROM clubs WHERE owner_id = ?", owner.ID)
		db.Gorm().Exec("DELETE FROM files WHERE owner_id = ?", owner.ID)
		db.Gorm().Delete(&models.User{}, owner.ID)
	})
	file := func(created time.Time) *models.File {
		f := &models.File{PublicID: utils.NewPublicID(), OwnerID: owner.ID, Purpose: models.FilePurposeCheckIn,
			StorageKey: "it-sweep/" + utils.NewPublicID() + ".jpg", ContentType: "image/jpeg", SizeBytes: 1, Width: 1, Height: 1, CreatedAt: created}
		if err := files.Create(ctx, f); err != nil {
			t.Fatal(err)
		}
		all = append(all, f.StorageKey)
		return f
	}
	oldUnused, oldUsed, fresh := file(outboxQueued.AddDate(-1, 0, 0)), file(outboxQueued.AddDate(-1, 0, 0)), file(outboxNow)
	c, g := newClub(owner.ID, time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC))
	if err := clubs.CreateForOwner(ctx, c, g, time.Now(), 20); err != nil {
		t.Fatal(err)
	}
	ci := &models.CheckIn{PublicID: utils.NewPublicID(), ClubID: c.ID, UserID: owner.ID, CheckDate: c.StartDate, CreatedAt: time.Now(), FileID: &oldUsed.ID}
	if _, _, err := checkIns.CreateOnce(ctx, ci); err != nil {
		t.Fatal(err)
	}

	if _, err := outbox.SweepUnusedFiles(ctx, outboxQueued, outboxNow); err != nil {
		t.Fatal(err)
	}
	rows, _ := outbox.Pending(ctx, all)
	if len(rows) != 1 || rows[0].StorageKey != oldUnused.StorageKey || rows[0].Reason != models.DeletionUnusedUpload {
		t.Fatalf("queued = %+v, want only the old unused upload", rows)
	}
	if _, err := files.FindByID(ctx, oldUnused.ID); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("old unused files row = %v, want deleted", err)
	}
	for _, f := range []*models.File{oldUsed, fresh} {
		if _, err := files.FindByID(ctx, f.ID); err != nil {
			t.Fatalf("file %d must stay: %v", f.ID, err)
		}
	}

	avatar := "avatars/" + owner.PublicID + "/" + utils.NewPublicID() + ".jpg"
	if err := users.SetAvatarKey(ctx, owner.ID, &avatar, time.Now()); err != nil {
		t.Fatal(err)
	}
	stray := "it-sweep/" + utils.NewPublicID() + ".jpg"
	all = append(all, avatar, stray)
	got, err := outbox.Unreferenced(ctx, []string{fresh.StorageKey, oldUnused.StorageKey, avatar, stray})
	if err != nil || len(got) != 1 || got[0] != stray {
		t.Fatalf("unreferenced = %v (%v), want only the stray key", got, err)
	}
}

// Each delete path queues its object in the same transaction (task 032).
func TestDeletePathsQueueTheirObjects(t *testing.T) {
	db := openMigratedDB(t)
	users := repository.NewUserRepository(db)
	clubs := repository.NewClubRepository(db)
	files := repository.NewFileRepository(db)
	checkIns := repository.NewCheckInRepository(db)
	outbox := repository.NewStorageDeletionRepository(db)
	ctx := context.Background()
	owner := newUser("queue-" + utils.NewPublicID() + "@x.com")
	if err := users.Create(ctx, owner); err != nil {
		t.Fatal(err)
	}
	var all []string
	t.Cleanup(func() {
		db.Gorm().Exec("DELETE FROM storage_deletions WHERE storage_key IN ?", all)
		db.Gorm().Exec("DELETE FROM clubs WHERE owner_id = ?", owner.ID)
		db.Gorm().Exec("DELETE FROM files WHERE owner_id = ?", owner.ID)
		db.Gorm().Delete(&models.User{}, owner.ID)
	})
	at := time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)
	file := func() *models.File {
		f := &models.File{PublicID: utils.NewPublicID(), OwnerID: owner.ID, Purpose: models.FilePurposeCheckIn,
			StorageKey: "it-queue/" + utils.NewPublicID() + ".jpg", ContentType: "image/jpeg", SizeBytes: 1, Width: 1, Height: 1, CreatedAt: at}
		if err := files.Create(ctx, f); err != nil {
			t.Fatal(err)
		}
		all = append(all, f.StorageKey)
		return f
	}
	reasonOf := func(key string) string {
		rows, _ := outbox.Pending(ctx, []string{key})
		if len(rows) != 1 {
			return ""
		}
		return rows[0].Reason
	}

	unused := file()
	if err := files.DeleteUnused(ctx, unused, at); err != nil {
		t.Fatal(err)
	}
	if r := reasonOf(unused.StorageKey); r != models.DeletionUnusedUpload {
		t.Fatalf("unused upload reason = %q", r)
	}

	c, g := newClub(owner.ID, time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC))
	if err := clubs.CreateForOwner(ctx, c, g, at, 20); err != nil {
		t.Fatal(err)
	}
	photo := file()
	ci := &models.CheckIn{PublicID: utils.NewPublicID(), ClubID: c.ID, UserID: owner.ID, CheckDate: c.StartDate, CreatedAt: at, FileID: &photo.ID}
	ci, _, err := checkIns.CreateOnce(ctx, ci)
	if err != nil {
		t.Fatal(err)
	}
	if err := checkIns.Delete(ctx, ci, at); err != nil {
		t.Fatal(err)
	}
	if r := reasonOf(photo.StorageKey); r != models.DeletionCheckInCancelled {
		t.Fatalf("cancelled check-in reason = %q", r)
	}

	first := "avatars/" + owner.PublicID + "/" + utils.NewPublicID() + ".jpg"
	second := "avatars/" + owner.PublicID + "/" + utils.NewPublicID() + ".jpg"
	all = append(all, first, second)
	for _, k := range []*string{&first, &first, &second, nil} {
		if err := users.SetAvatarKey(ctx, owner.ID, k, at); err != nil {
			t.Fatal(err)
		}
	}
	if reasonOf(first) != models.DeletionAvatarReplaced || reasonOf(second) != models.DeletionAvatarReplaced {
		t.Fatal("replaced and removed avatars must both be queued")
	}
}
