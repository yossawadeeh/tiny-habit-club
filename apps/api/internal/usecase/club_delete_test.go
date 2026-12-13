package usecase_test

import (
	"context"
	"net/http"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"tiny-habit-club/api/internal/usecase"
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
	_, err := e.clubUC.Get(ctx, e.ownerID, e.clubID)
	wantAppError(t, err, usecase.ErrClubNotFound)
	if e.checkIns.count() != 0 || e.files.count() != 0 {
		t.Fatalf("data rolled back: check-ins=%d files=%d", e.checkIns.count(), e.files.count())
	}
	orphans := logs.FilterMessage("orphan storage object").All()
	if len(orphans) != 1 || orphans[0].ContextMap()["key"] != key {
		t.Fatalf("orphan log = %+v, want one entry for %s", orphans, key)
	}
}
