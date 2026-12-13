package usecase_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"tiny-habit-club/api/internal/usecase"
	apperror "tiny-habit-club/api/shared/error"
)

const thirdID uint = 10

func TestOwnerRemovesAMemberUS52(t *testing.T) {
	e := newMembershipEnv(t)
	ctx := context.Background()
	c, err := e.members.Remove(ctx, e.ownerID, e.clubID, fakeUserPublicID(friendID), false)
	if err != nil {
		t.Fatal(err)
	}
	if c.MemberCount != 1 || c.Club.InviteToken != e.token {
		t.Fatalf("club after removal: members=%d token changed=%v", c.MemberCount, c.Club.InviteToken != e.token)
	}
	// Same outcome as leaving (US-5.2 AC2): access ends, the row stays with left_at.
	_, err = e.clubUC.Get(ctx, friendID, e.clubID)
	wantAppError(t, err, usecase.ErrClubNotFound)
	_, err = e.uc.Today(ctx, friendID, e.clubID)
	wantAppError(t, err, usecase.ErrClubNotFound)
	rows := e.clubs.memberRows(1, friendID)
	if len(rows) != 1 || rows[0].LeftAt == nil || !rows[0].LeftAt.Equal(e.clock.Now()) {
		t.Fatalf("rows = %+v, want left_at set by the server clock (BR-M6)", rows)
	}
}

func TestRemoveWithResetInviteKillsTheOldLinkUS52AC4(t *testing.T) {
	e := newMembershipEnv(t)
	ctx := context.Background()
	c, err := e.members.Remove(ctx, e.ownerID, e.clubID, fakeUserPublicID(friendID), true)
	if err != nil {
		t.Fatal(err)
	}
	if c.Club.InviteToken == e.token || len(c.Club.InviteToken) < 22 {
		t.Fatalf("invite token %q, want a new unguessable one", c.Club.InviteToken)
	}
	_, err = e.clubUC.Join(ctx, friendID, e.token)
	wantAppError(t, err, usecase.ErrInviteInvalid)
	if _, err := e.clubUC.Join(ctx, 12, c.Club.InviteToken); err != nil {
		t.Fatalf("the new link works for others: %v", err)
	}
}

func TestRemovedMemberCanComeBackWithTheOldLinkWhenNotReset(t *testing.T) {
	e := newMembershipEnv(t)
	ctx := context.Background()
	if _, err := e.members.Remove(ctx, e.ownerID, e.clubID, fakeUserPublicID(friendID), false); err != nil {
		t.Fatal(err)
	}
	if _, err := e.clubUC.Join(ctx, friendID, e.token); err != nil {
		t.Fatalf("rejoin with the old link: %v", err)
	}
}

func TestOnlyTheOwnerRemovesMembersPRD10(t *testing.T) {
	e := newMembershipEnv(t)
	ctx := context.Background()
	if _, err := e.clubUC.Join(ctx, thirdID, e.token); err != nil {
		t.Fatal(err)
	}
	_, err := e.members.Remove(ctx, thirdID, e.clubID, fakeUserPublicID(friendID), true)
	wantAppError(t, err, usecase.ErrClubOwnerOnly)
	_, err = e.members.Remove(ctx, 11, e.clubID, fakeUserPublicID(friendID), true)
	wantAppError(t, err, usecase.ErrClubNotFound)
	if _, err := e.clubUC.Get(ctx, friendID, e.clubID); err != nil {
		t.Fatalf("friend lost access after refused removals: %v", err)
	}
	if c, _ := e.clubUC.Get(ctx, e.ownerID, e.clubID); c.Club.InviteToken != e.token {
		t.Fatal("a refused removal reset the invite link")
	}
}

func TestOwnerCannotRemoveThemself(t *testing.T) {
	e := newMembershipEnv(t)
	_, err := e.members.Remove(context.Background(), e.ownerID, e.clubID, fakeUserPublicID(e.ownerID), false)
	wantAppError(t, err, usecase.ErrCannotRemoveOwner)
	if ae, _ := apperror.As(err); ae.HTTPStatus != http.StatusForbidden {
		t.Fatalf("status %d, want 403", ae.HTTPStatus)
	}
}

func TestRemovingSomeoneNotInTheClubIsNotFoundAndKeepsTheLink(t *testing.T) {
	e := newMembershipEnv(t)
	ctx := context.Background()
	if _, err := e.members.Remove(ctx, e.ownerID, e.clubID, fakeUserPublicID(friendID), false); err != nil {
		t.Fatal(err)
	}
	_, err := e.members.Remove(ctx, e.ownerID, e.clubID, fakeUserPublicID(friendID), true)
	wantAppError(t, err, usecase.ErrMemberNotFound)
	_, err = e.members.Remove(ctx, e.ownerID, e.clubID, "no-such-user", true)
	wantAppError(t, err, usecase.ErrMemberNotFound)
	if c, _ := e.clubUC.Get(ctx, e.ownerID, e.clubID); c.Club.InviteToken != e.token {
		t.Fatal("the link was reset although nobody was removed")
	}
}

func TestListMembersOwnerFirstWithJoinDayInBangkok(t *testing.T) {
	e := newMembershipEnv(t) // friend joined Wed 25 Nov 23:30 Bangkok
	ctx := context.Background()
	e.clock.Advance(time.Hour) // 00:30 Thu 26 Nov in Bangkok, still the 25th in UTC
	if _, err := e.clubUC.Join(ctx, thirdID, e.token); err != nil {
		t.Fatal(err)
	}

	list, err := e.members.ListMembers(ctx, friendID, e.clubID)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 3 {
		t.Fatalf("%d members, want 3", len(list))
	}
	if list[0].Member.UserID != e.ownerID || list[0].Member.Role != "owner" || list[0].IsMe {
		t.Fatalf("first = %+v, want the owner", list[0])
	}
	if list[1].Member.UserID != friendID || !list[1].IsMe || list[1].JoinedOn.Format("2006-01-02") != "2026-11-25" {
		t.Fatalf("second = %+v, want me, joined 2026-11-25", list[1])
	}
	if list[2].Member.UserID != thirdID || list[2].JoinedOn.Format("2006-01-02") != "2026-11-26" {
		t.Fatalf("third joined on %s, want 2026-11-26 (Bangkok, BR-T)", list[2].JoinedOn.Format("2006-01-02"))
	}

	if _, err := e.members.Remove(ctx, e.ownerID, e.clubID, fakeUserPublicID(thirdID), false); err != nil {
		t.Fatal(err)
	}
	if list, _ := e.members.ListMembers(ctx, e.ownerID, e.clubID); len(list) != 2 {
		t.Fatalf("%d members after removal, want 2", len(list))
	}
	_, err = e.members.ListMembers(ctx, thirdID, e.clubID)
	wantAppError(t, err, usecase.ErrClubNotFound)
}
