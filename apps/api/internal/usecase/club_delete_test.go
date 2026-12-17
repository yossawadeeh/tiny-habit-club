package usecase_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/models"
	apperror "tiny-habit-club/api/shared/error"
	"tiny-habit-club/api/shared/utils"
)

// withPhotos gives the club an owner check-in with a photo and a friend
// check-in without one; it returns the photo's storage key.
func (e *membershipEnv) withPhotos(t *testing.T) string {
	t.Helper()
	e.checkIn(t, usecase.CreateCheckInInput{FileID: e.upload(t, e.ownerID)})
	if _, _, err := e.uc.Create(context.Background(), friendID, e.clubID, usecase.CreateCheckInInput{Message: "วิ่งแล้ว"}); err != nil {
		t.Fatal(err)
	}
	keys := e.storage.keys()
	if len(keys) != 1 || e.checkIns.count() != 2 || e.files.count() != 1 {
		t.Fatalf("setup: keys=%v check-ins=%d files=%d", keys, e.checkIns.count(), e.files.count())
	}
	return keys[0]
}

func TestOwnerDeletesTheClubWithAllItsDataUS53E21(t *testing.T) {
	e := newMembershipEnv(t)
	ctx := context.Background()
	e.withPhotos(t)

	if err := e.members.DeleteClub(ctx, e.ownerID, e.clubID, "  วิ่งเช้า 3 กม.  "); err != nil {
		t.Fatalf("delete with the name padded by spaces ([C #39]): %v", err)
	}
	for _, id := range []uint{e.ownerID, friendID} {
		_, err := e.clubUC.Get(ctx, id, e.clubID)
		wantAppError(t, err, usecase.ErrClubNotFound)
		if mine, _ := e.clubUC.ListMine(ctx, id); len(mine) != 0 {
			t.Fatalf("user %d still lists the club", id)
		}
	}
	if e.checkIns.count() != 0 || e.files.count() != 0 || len(e.clubs.memberRows(1, friendID)) != 0 {
		t.Fatalf("left behind: check-ins=%d files=%d", e.checkIns.count(), e.files.count())
	}
	runCleanup(t, e.files.outbox, e.storage)
	if keys := e.storage.keys(); len(keys) != 0 {
		t.Fatalf("photos left in storage: %v (E21)", keys)
	}
	_, err := e.clubUC.Join(ctx, 12, e.token)
	wantAppError(t, err, usecase.ErrInviteInvalid)
}

func TestDeleteNeedsTheExactClubNameC39(t *testing.T) {
	e := newMembershipEnv(t)
	ctx := context.Background()
	for _, typed := range []string{"", "วิ่งเช้า 3 กม", "วิ่งเช้า  3 กม.", "วิ่งเช้า 3 กม. ไหม"} {
		err := e.members.DeleteClub(ctx, e.ownerID, e.clubID, typed)
		wantAppError(t, err, usecase.ErrClubDeleteNameMismatch)
		if ae, _ := apperror.As(err); ae.HTTPStatus != http.StatusBadRequest {
			t.Fatalf("%q: status %d, want 400", typed, ae.HTTPStatus)
		}
	}
	if _, err := e.clubUC.Get(ctx, e.ownerID, e.clubID); err != nil {
		t.Fatalf("club gone after refused deletes: %v", err)
	}
}

func TestOnlyTheOwnerDeletesTheClubPRD10(t *testing.T) {
	e := newMembershipEnv(t)
	ctx := context.Background()
	err := e.members.DeleteClub(ctx, friendID, e.clubID, "วิ่งเช้า 3 กม.")
	wantAppError(t, err, usecase.ErrClubOwnerOnly)
	err = e.members.DeleteClub(ctx, 11, e.clubID, "วิ่งเช้า 3 กม.")
	wantAppError(t, err, usecase.ErrClubNotFound)
	if _, err := e.clubUC.Get(ctx, friendID, e.clubID); err != nil {
		t.Fatalf("club gone after refused deletes: %v", err)
	}
}

func TestDeleteClubQueuesThePhotosInTheSameStepE21(t *testing.T) {
	e := newMembershipEnv(t)
	key := e.withPhotos(t)

	if err := e.members.DeleteClub(context.Background(), e.ownerID, e.clubID, "วิ่งเช้า 3 กม."); err != nil {
		t.Fatal(err)
	}
	// The request does not touch storage: the worker does, even after a restart.
	if q := e.files.outbox.queued(); len(q) != 1 || q[0] != key {
		t.Fatalf("queued = %v, want the club's photo %s", q, key)
	}
	if keys := e.storage.keys(); len(keys) != 1 {
		t.Fatalf("storage = %v, want the photo still there until the worker runs", keys)
	}
	runCleanup(t, e.files.outbox, e.storage)
	if keys, q := e.storage.keys(), e.files.outbox.queued(); len(keys) != 0 || len(q) != 0 {
		t.Fatalf("after the worker: storage=%v queued=%v, want both empty", keys, q)
	}
}

func TestFailedPhotoDeleteStaysQueuedAndIsRetried(t *testing.T) {
	e := newMembershipEnv(t)
	ctx := context.Background()
	key := e.withPhotos(t)
	if err := e.members.DeleteClub(ctx, e.ownerID, e.clubID, "วิ่งเช้า 3 กม."); err != nil {
		t.Fatal(err)
	}
	_, err := e.clubUC.Get(ctx, e.ownerID, e.clubID)
	wantAppError(t, err, usecase.ErrClubNotFound) // the data is gone whatever storage does

	core, logs := observer.New(zap.WarnLevel)
	clock := &utils.FixedClock{T: time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)}
	st := &failingStorage{fakeStorage: e.storage, fail: map[string]bool{key: true}}
	worker := usecase.NewStorageCleanupUsecase(e.files.outbox, st, clock, zap.New(core))

	if n, err := worker.RunOnce(ctx); err != nil || n != 1 {
		t.Fatalf("first round handled %d (%v), want 1", n, err)
	}
	rows, _ := e.files.outbox.Pending(ctx, []string{key})
	if len(rows) != 1 || rows[0].Attempts != 1 || !rows[0].NextAttemptAt.Equal(clock.T.Add(time.Minute)) {
		t.Fatalf("after a failure = %+v, want attempts 1 and a retry in a minute", rows)
	}
	got := logs.FilterMessage("storage delete failed, will retry").All()
	if len(got) != 1 || got[0].ContextMap()["key"] != key || got[0].ContextMap()["reason"] != "AccessDenied: denied" {
		t.Fatalf("logs = %+v, want the key and the reason only", got)
	}
	if n, _ := worker.RunOnce(ctx); n != 0 {
		t.Fatalf("retried before the backoff: %d rows", n)
	}

	clock.Advance(time.Minute)
	delete(st.fail, key) // storage is back
	if n, err := worker.RunOnce(ctx); err != nil || n != 1 {
		t.Fatalf("retry handled %d (%v), want 1", n, err)
	}
	if keys, q := e.storage.keys(), e.files.outbox.queued(); len(keys) != 0 || len(q) != 0 {
		t.Fatalf("storage=%v queued=%v, want both empty after the retry", keys, q)
	}
}

func TestCleanupBackoffDoublesUpToSixHours(t *testing.T) {
	for attempts, want := range map[int]time.Duration{1: time.Minute, 2: 2 * time.Minute, 4: 8 * time.Minute, 30: 6 * time.Hour} {
		if got := usecase.CleanupBackoff(attempts); got != want {
			t.Errorf("backoff(%d) = %v, want %v", attempts, got, want)
		}
	}
}

func TestAPanicInStorageCleanupIsLoggedNotACrash(t *testing.T) {
	e := newMembershipEnv(t)
	e.withPhotos(t)
	if err := e.members.DeleteClub(context.Background(), e.ownerID, e.clubID, "วิ่งเช้า 3 กม."); err != nil {
		t.Fatal(err)
	}
	core, logs := observer.New(zap.WarnLevel)
	worker := usecase.NewStorageCleanupUsecase(e.files.outbox, panickingStorage{e.storage}, e.clock, zap.New(core))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); worker.Run(ctx) }() // the test binary would die here without recover
	deadline := time.Now().Add(2 * time.Second)
	for logs.FilterMessage("storage cleanup failed").Len() == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	<-done
	got := logs.FilterMessage("storage cleanup failed").All()
	if len(got) != 1 || got[0].Level != zap.ErrorLevel {
		t.Fatalf("panic logs = %+v", got)
	}
	if len(e.files.outbox.queued()) != 1 {
		t.Fatal("the photo must stay queued after a panic")
	}
}

// goneCheckIns and goneGoals answer like Postgres when the club was deleted
// while the insert waited on its row lock: a club_id foreign-key violation.
type goneCheckIns struct{ *fakeCheckIns }

func (goneCheckIns) CreateOnce(context.Context, *models.CheckIn) (*models.CheckIn, bool, error) {
	return nil, false, repository.ErrClubGone
}

type goneGoals struct{ *fakeClubs }

func (goneGoals) ReplacePendingGoal(context.Context, uint, time.Time, *models.ClubGoal) error {
	return repository.ErrClubGone
}

func TestWritesThatLoseTheRaceWithDeleteAreClubNotFound(t *testing.T) {
	e := newMembershipEnv(t)
	ctx := context.Background()
	checkIns := usecase.NewCheckInUsecase(testConfig(t), e.clubs, goneCheckIns{e.checkIns}, newFakeActivities(e.checkIns, e.clubs), e.files, e.storage, e.clock, zap.NewNop(), noStream(e.clock))
	_, _, err := checkIns.Create(ctx, e.ownerID, e.clubID, usecase.CreateCheckInInput{})
	wantAppError(t, err, usecase.ErrClubNotFound)

	clubs := usecase.NewClubUsecase(testConfig(t), goneGoals{e.clubs}, newFakeRateLimits(), e.clock, e.parts.events, e.acts)
	_, err = clubs.ChangeGoal(ctx, e.ownerID, e.clubID, "daily", 1)
	wantAppError(t, err, usecase.ErrClubNotFound)
}

// The API trims the same characters as the web (JavaScript trim plus U+0085),
// so a name pasted with a byte order mark still matches ([C #39]).
func TestNamesAreTrimmedLikeTheWeb(t *testing.T) {
	e := newMembershipEnv(t)
	ctx := context.Background()
	in := validClub()
	in.Name = "\uFEFF📚 อ่านหนังสือ\u00A0"
	in.Description = "\uFEFFวันละหน้า\u0085"
	c, err := e.clubUC.Create(ctx, e.ownerID, in)
	if err != nil {
		t.Fatal(err)
	}
	if c.Club.Name != "📚 อ่านหนังสือ" || c.Club.Description == nil || *c.Club.Description != "วันละหน้า" {
		t.Fatalf("created name %q description %v", c.Club.Name, c.Club.Description)
	}
	renamed, err := e.clubUC.UpdateInfo(ctx, e.ownerID, c.Club.PublicID, usecase.UpdateClubInput{Name: "\uFEFFอ่านเล่ม\uFEFF", Emoji: "📚"})
	if err != nil || renamed.Club.Name != "อ่านเล่ม" {
		t.Fatalf("renamed %q %v", renamed.Club.Name, err)
	}

	if err := e.members.DeleteClub(ctx, e.ownerID, e.clubID, "\uFEFF วิ่งเช้า 3 กม.\u0085\u3000"); err != nil {
		t.Fatalf("delete with a BOM and other trimmed spaces: %v", err)
	}
	err = e.members.DeleteClub(ctx, e.ownerID, c.Club.PublicID, "\u200Bอ่านเล่ม")
	wantAppError(t, err, usecase.ErrClubDeleteNameMismatch)
}
