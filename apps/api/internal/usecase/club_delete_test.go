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
	usecase.WaitForStorageCleanup(e.members)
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

func TestFailedPhotoDeleteIsLoggedAndDoesNotRollBack(t *testing.T) {
	e := newMembershipEnv(t)
	ctx := context.Background()
	key := e.withPhotos(t)
	core, logs := observer.New(zap.WarnLevel)
	st := &failingStorage{fakeStorage: e.storage, fail: map[string]bool{key: true}}
	uc := usecase.NewMembershipUsecase(testConfig(t), e.clubs, e.repo, st, e.clock, zap.New(core))

	if err := uc.DeleteClub(ctx, e.ownerID, e.clubID, "วิ่งเช้า 3 กม."); err != nil {
		t.Fatalf("a storage failure must not fail the delete: %v", err)
	}
	usecase.WaitForStorageCleanup(uc)
	_, err := e.clubUC.Get(ctx, e.ownerID, e.clubID)
	wantAppError(t, err, usecase.ErrClubNotFound)
	if e.checkIns.count() != 0 || e.files.count() != 0 {
		t.Fatalf("data rolled back: check-ins=%d files=%d", e.checkIns.count(), e.files.count())
	}
	orphans := logs.FilterMessage("orphan storage object").All()
	if len(orphans) != 1 {
		t.Fatalf("orphan logs = %+v, want one", orphans)
	}
	if f := orphans[0].ContextMap(); f["key"] != key || f["club"] != e.clubID || f["reason"] != "AccessDenied: denied" {
		t.Fatalf("orphan log fields = %v, want key %s, club %s and the reason", f, key, e.clubID)
	}
}

func TestPhotosAreDeletedEvenIfTheRequestIsCancelledE21(t *testing.T) {
	e := newMembershipEnv(t)
	e.withPhotos(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	core, logs := observer.New(zap.WarnLevel)
	uc := usecase.NewMembershipUsecase(testConfig(t), e.clubs, &cancelAfterDelete{fakeMembership: e.repo, cancel: cancel},
		e.storage, e.clock, zap.New(core))

	if err := uc.DeleteClub(ctx, e.ownerID, e.clubID, "วิ่งเช้า 3 กม."); err != nil {
		t.Fatal(err)
	}
	usecase.WaitForStorageCleanup(uc)
	if keys := e.storage.keys(); len(keys) != 0 {
		t.Fatalf("photos left after the request was cancelled: %v", keys)
	}
	if n := logs.Len(); n != 0 {
		t.Fatalf("%d warnings, want none", n)
	}
}

func TestAPanicInPhotoCleanupIsLoggedNotACrash(t *testing.T) {
	e := newMembershipEnv(t)
	e.withPhotos(t)
	core, logs := observer.New(zap.WarnLevel)
	uc := usecase.NewMembershipUsecase(testConfig(t), e.clubs, e.repo, panickingStorage{e.storage}, e.clock, zap.New(core))

	if err := uc.DeleteClub(context.Background(), e.ownerID, e.clubID, "วิ่งเช้า 3 กม."); err != nil {
		t.Fatal(err)
	}
	usecase.WaitForStorageCleanup(uc) // the test binary would die here without recover
	got := logs.FilterMessage("photo cleanup panicked").All()
	if len(got) != 1 || got[0].Level != zap.ErrorLevel || got[0].ContextMap()["club"] != e.clubID {
		t.Fatalf("panic logs = %+v", got)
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
	checkIns := usecase.NewCheckInUsecase(testConfig(t), e.clubs, goneCheckIns{e.checkIns}, e.files, e.storage, e.clock, zap.NewNop())
	_, _, err := checkIns.Create(ctx, e.ownerID, e.clubID, usecase.CreateCheckInInput{})
	wantAppError(t, err, usecase.ErrClubNotFound)

	clubs := usecase.NewClubUsecase(testConfig(t), goneGoals{e.clubs}, newFakeRateLimits(), e.clock)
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
