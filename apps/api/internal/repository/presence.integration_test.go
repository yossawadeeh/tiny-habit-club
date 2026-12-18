//go:build integration

package repository_test

import (
	"context"
	"testing"
	"time"

	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/shared/utils"
)

// Last seen goes on the active membership only, never backwards; a member
// who left gets no update and is not listed, and joining again starts with
// none (task 042, RT-W9, RT-W13).
func TestLastSeenIsKeptOnTheActiveMembershipOnly(t *testing.T) {
	db := openMigratedDB(t)
	users := repository.NewUserRepository(db)
	clubs := repository.NewClubRepository(db)
	members := repository.NewMembershipRepository(db)
	presence := repository.NewPresenceRepository(db)
	ctx := context.Background()
	owner := newUser("seen-o-" + utils.NewPublicID() + "@x.com")
	friend := newUser("seen-f-" + utils.NewPublicID() + "@x.com")
	for _, u := range []*models.User{owner, friend} {
		if err := users.Create(ctx, u); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		db.Exec("DELETE FROM clubs WHERE owner_id = ?", owner.ID)
		db.Delete(&models.User{}, []uint{owner.ID, friend.ID})
	})
	day := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	c, g := newClub(owner.ID, day)
	if err := clubs.CreateForOwner(ctx, c, g, day, 20); err != nil {
		t.Fatal(err)
	}
	if err := clubs.Join(ctx, c.ID, friend.ID, c.InviteToken, day, 30, 20); err != nil {
		t.Fatal(err)
	}

	lastSeen := func() map[string]*time.Time {
		t.Helper()
		list, err := presence.ActiveMembers(ctx, c.ID)
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]*time.Time{}
		for _, m := range list {
			out[m.PublicID] = m.LastSeenAt
		}
		return out
	}
	if got := lastSeen(); len(got) != 2 || got[owner.PublicID] != nil || got[friend.PublicID] != nil {
		t.Fatalf("before = %v", got)
	}

	at := time.Date(2026, 11, 25, 13, 0, 0, 0, time.UTC)
	for _, ts := range []time.Time{at, at.Add(-time.Minute)} { // a late, older write loses
		if err := presence.SetLastSeen(ctx, c.ID, friend.ID, ts); err != nil {
			t.Fatal(err)
		}
	}
	if got := lastSeen()[friend.PublicID]; got == nil || !got.Equal(at) {
		t.Fatalf("friend last seen %v, want %v", got, at)
	}

	if err := members.Leave(ctx, c.ID, friend.ID, at.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := presence.SetLastSeen(ctx, c.ID, friend.ID, at.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	var row models.ClubMember
	db.Where("club_id = ? AND user_id = ?", c.ID, friend.ID).Take(&row)
	if row.LastSeenAt == nil || !row.LastSeenAt.Equal(at) {
		t.Fatalf("left member's last seen = %v, want %v untouched", row.LastSeenAt, at)
	}
	if _, listed := lastSeen()[friend.PublicID]; listed {
		t.Fatal("member who left still listed")
	}

	c2 := &models.Club{}
	db.First(c2, c.ID)
	if err := clubs.Join(ctx, c.ID, friend.ID, c2.InviteToken, at.Add(3*time.Hour), 30, 20); err != nil {
		t.Fatal(err)
	}
	if got, listed := lastSeen()[friend.PublicID]; !listed || got != nil {
		t.Fatalf("rejoined member's last seen = %v, want none", got)
	}
}
