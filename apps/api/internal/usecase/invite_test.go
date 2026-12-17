package usecase_test

import (
	"context"
	"testing"
	"time"
)

func clubWithInvite(t *testing.T, e *clubEnv) (publicID, token string) {
	t.Helper()
	c, err := e.uc.Create(context.Background(), 7, validClub())
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Club.InviteToken) < 22 {
		t.Fatalf("invite token %q is too short to be unguessable (US-4.1 AC4)", c.Club.InviteToken)
	}
	return c.Club.PublicID, c.Club.InviteToken
}

func TestEachClubGetsItsOwnInviteToken(t *testing.T) {
	e := newClubEnv(t)
	_, a := clubWithInvite(t, e)
	_, b := clubWithInvite(t, e)
	if a == b {
		t.Fatal("two clubs share an invite token")
	}
}

func TestPreviewShowsTheClubWithoutJoining(t *testing.T) {
	e := newClubEnv(t)
	_, token := clubWithInvite(t, e)
	p, err := e.uc.PreviewInvite(context.Background(), token, 0)
	if err != nil {
		t.Fatal(err)
	}
	if p.Club.Club.Name != "วิ่งเช้า 3 กม." || p.Club.MemberCount != 1 || p.IsMember {
		t.Fatalf("preview = %+v", p)
	}
	if mine, _ := e.uc.ListMine(context.Background(), 9); len(mine) != 0 {
		t.Fatal("previewing must not join")
	}
}

func TestPreviewTellsAMemberTheyAreAlreadyIn(t *testing.T) {
	e := newClubEnv(t)
	_, token := clubWithInvite(t, e)
	p, err := e.uc.PreviewInvite(context.Background(), token, 7)
	if err != nil || !p.IsMember {
		t.Fatalf("owner preview: %+v %v", p, err)
	}
}

func TestJoinMakesTheUserAMemberRightAway(t *testing.T) {
	e := newClubEnv(t)
	id, token := clubWithInvite(t, e)
	c, err := e.uc.Join(context.Background(), 9, token)
	if err != nil {
		t.Fatal(err)
	}
	if c.Club.PublicID != id || c.Role != "member" || c.MemberCount != 2 {
		t.Fatalf("joined club = role %s members %d", c.Role, c.MemberCount)
	}
	if _, err := e.uc.Get(context.Background(), 9, id); err != nil {
		t.Fatalf("new member can't open the club: %v", err)
	}
}

func TestJoiningAgainJustReturnsTheClub(t *testing.T) {
	e := newClubEnv(t)
	_, token := clubWithInvite(t, e)
	if _, err := e.uc.Join(context.Background(), 9, token); err != nil {
		t.Fatal(err)
	}
	c, err := e.uc.Join(context.Background(), 9, token)
	if err != nil || c.MemberCount != 2 {
		t.Fatalf("second join: members=%d err=%v (US-4.3 AC4)", c.MemberCount, err)
	}
}

func TestBadLinksAllGiveTheSameMessage(t *testing.T) {
	e := newClubEnv(t)
	id, token := clubWithInvite(t, e)
	ctx := context.Background()
	if _, err := e.uc.ResetInvite(ctx, 7, id); err != nil {
		t.Fatal(err)
	}
	for name, tok := range map[string]string{"reset link": token, "unknown": "no-such-token-000000000", "empty": ""} {
		_, err := e.uc.PreviewInvite(ctx, tok, 0)
		wantCode(t, err, "INVITE_INVALID")
		_, err = e.uc.Join(ctx, 9, tok)
		wantCode(t, err, "INVITE_INVALID")
		_ = name
	}
}

// A reset that lands after the link was looked up but before the join is
// written still turns the join down (task 031, US-4.2 AC1).
func TestJoinFailsWhenTheLinkIsResetDuringTheJoin(t *testing.T) {
	e := newClubEnv(t)
	id, token := clubWithInvite(t, e)
	ctx := context.Background()
	e.clubs.afterInviteLookup = func() {
		e.clubs.afterInviteLookup = nil
		if _, err := e.uc.ResetInvite(ctx, 7, id); err != nil {
			t.Fatal(err)
		}
	}
	_, err := e.uc.Join(ctx, 9, token)
	wantCode(t, err, "INVITE_INVALID")
	if _, err := e.uc.Get(ctx, 9, id); err == nil {
		t.Fatal("joined through a link that was reset mid-join")
	}
}

func TestResetKeepsExistingMembersAndIsOwnerOnly(t *testing.T) {
	e := newClubEnv(t)
	id, token := clubWithInvite(t, e)
	ctx := context.Background()
	if _, err := e.uc.Join(ctx, 9, token); err != nil {
		t.Fatal(err)
	}
	_, err := e.uc.ResetInvite(ctx, 9, id)
	wantCode(t, err, "CLUB_OWNER_ONLY")

	c, err := e.uc.ResetInvite(ctx, 7, id)
	if err != nil || c.Club.InviteToken == token {
		t.Fatalf("reset: %v token unchanged=%v", err, c != nil && c.Club.InviteToken == token)
	}
	if _, err := e.uc.Get(ctx, 9, id); err != nil {
		t.Fatalf("existing member lost access after reset (US-4.2 AC1): %v", err)
	}
	if _, err := e.uc.Join(ctx, 10, c.Club.InviteToken); err != nil {
		t.Fatalf("new link must work: %v", err)
	}
}

func TestCannotJoinAFullClub(t *testing.T) {
	e := newClubEnv(t)
	_, token := clubWithInvite(t, e)
	ctx := context.Background()
	for u := uint(100); u < 129; u++ { // owner + 29 = 30
		if _, err := e.uc.Join(ctx, u, token); err != nil {
			t.Fatalf("member %d: %v", u, err)
		}
	}
	_, err := e.uc.Join(ctx, 200, token)
	wantCode(t, err, "CLUB_FULL")
}

func TestCannotJoinWhenAlreadyInTwentyClubs(t *testing.T) {
	e := newClubEnv(t)
	_, token := clubWithInvite(t, e)
	ctx := context.Background()
	for i := 0; i < 20; i++ {
		if _, err := e.uc.Create(ctx, 9, validClub()); err != nil {
			t.Fatal(err)
		}
		if (i+1)%10 == 0 {
			e.clock.Advance(24 * time.Hour)
		}
	}
	_, err := e.uc.Join(ctx, 9, token)
	wantCode(t, err, "CLUB_LIMIT")
}
