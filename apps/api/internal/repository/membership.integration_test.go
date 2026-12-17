//go:build integration

package repository_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/shared/utils"
)

func TestLeaveSetsLeftAtAndRejoinAddsANewRow(t *testing.T) {
	db := openMigratedDB(t)
	users := repository.NewUserRepository(db)
	clubs := repository.NewClubRepository(db)
	members := repository.NewMembershipRepository(db)
	ctx := context.Background()
	owner := newUser("leave-o-" + utils.NewPublicID() + "@x.com")
	friend := newUser("leave-f-" + utils.NewPublicID() + "@x.com")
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
	firstJoin := time.Date(2026, 11, 2, 3, 0, 0, 0, time.UTC)
	if err := clubs.Join(ctx, c.ID, friend.ID, c.InviteToken, firstJoin, 30, 20); err != nil {
		t.Fatal(err)
	}
	ci := &models.CheckIn{PublicID: utils.NewPublicID(), ClubID: c.ID, UserID: friend.ID, CheckDate: day.AddDate(0, 0, 2), CreatedAt: firstJoin}
	if _, _, err := repository.NewCheckInRepository(db).CreateOnce(ctx, ci); err != nil {
		t.Fatal(err)
	}

	// The owner's row is never touched (BR-M4), even if the usecase check is bypassed.
	if err := members.Leave(ctx, c.ID, owner.ID, firstJoin); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("owner leave = %v, want ErrNotFound", err)
	}
	leftAt := time.Date(2026, 11, 19, 3, 0, 0, 0, time.UTC)
	if err := members.Leave(ctx, c.ID, friend.ID, leftAt); err != nil {
		t.Fatal(err)
	}
	if err := members.Leave(ctx, c.ID, friend.ID, leftAt); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("second leave = %v, want ErrNotFound", err)
	}
	if _, err := clubs.FindForMember(ctx, c.PublicID, friend.ID, day); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("FindForMember after leaving = %v, want ErrNotFound", err)
	}
	if ok, _ := clubs.IsActiveMember(ctx, c.ID, friend.ID); ok {
		t.Fatal("still an active member")
	}
	if list, _ := clubs.ListForUser(ctx, friend.ID, day); len(list) != 0 {
		t.Fatalf("club still listed: %+v", list)
	}
	if s, _ := clubs.FindForMember(ctx, c.PublicID, owner.ID, day); s.MemberCount != 1 {
		t.Fatalf("member count = %d, want 1", s.MemberCount)
	}

	rejoin := time.Date(2026, 11, 25, 3, 0, 0, 0, time.UTC)
	if err := clubs.Join(ctx, c.ID, friend.ID, c.InviteToken, rejoin, 30, 20); err != nil {
		t.Fatalf("rejoin: %v", err)
	}
	s, err := clubs.FindForMember(ctx, c.PublicID, friend.ID, day)
	if err != nil || !s.JoinedAt.Equal(rejoin) {
		t.Fatalf("joinedAt = %v (%v), want the latest join %v (E13)", s.JoinedAt, err, rejoin)
	}
	var rows []models.ClubMember
	db.Gorm().Where("club_id = ? AND user_id = ?", c.ID, friend.ID).Order("id").Find(&rows)
	if len(rows) != 2 || rows[0].LeftAt == nil || !rows[0].LeftAt.Equal(leftAt) || rows[1].LeftAt != nil {
		t.Fatalf("rows = %+v, want the old row with left_at and a new active row (BR-M6)", rows)
	}
	var kept int64
	db.Gorm().Model(&models.CheckIn{}).Where("club_id = ? AND user_id = ?", c.ID, friend.ID).Count(&kept)
	if kept != 1 {
		t.Fatalf("%d check-ins, want the old one kept", kept)
	}
}

func TestRemoveAndInviteResetHappenTogether(t *testing.T) {
	db := openMigratedDB(t)
	users := repository.NewUserRepository(db)
	clubs := repository.NewClubRepository(db)
	members := repository.NewMembershipRepository(db)
	ctx := context.Background()
	owner := newUser("remove-o-" + utils.NewPublicID() + "@x.com")
	friend := newUser("remove-f-" + utils.NewPublicID() + "@x.com")
	other := newUser("remove-x-" + utils.NewPublicID() + "@x.com")
	for _, u := range []*models.User{owner, friend, other} {
		if err := users.Create(ctx, u); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		db.Exec("DELETE FROM clubs WHERE owner_id = ?", owner.ID)
		db.Delete(&models.User{}, []uint{owner.ID, friend.ID, other.ID})
	})
	day := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	c, g := newClub(owner.ID, day)
	if err := clubs.CreateForOwner(ctx, c, g, day, 20); err != nil {
		t.Fatal(err)
	}
	joined := time.Date(2026, 11, 2, 3, 0, 0, 0, time.UTC)
	if err := clubs.Join(ctx, c.ID, friend.ID, c.InviteToken, joined, 30, 20); err != nil {
		t.Fatal(err)
	}

	list, err := members.ListActive(ctx, c.ID)
	if err != nil || len(list) != 2 {
		t.Fatalf("list = %+v %v", list, err)
	}
	if list[0].UserID != owner.ID || list[0].Role != models.RoleOwner || list[1].PublicID != friend.PublicID ||
		list[1].DisplayName != friend.DisplayName || !list[1].JoinedAt.Equal(joined) {
		t.Fatalf("list = %+v, want owner then friend with name and join time", list)
	}
	m, err := members.FindActive(ctx, c.ID, friend.PublicID)
	if err != nil || m.UserID != friend.ID {
		t.Fatalf("FindActive = %+v %v", m, err)
	}
	if _, err := members.FindActive(ctx, c.ID, other.PublicID); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("FindActive for a non-member = %v, want ErrNotFound", err)
	}

	// Nobody to remove → the reset is rolled back with it.
	at := time.Date(2026, 11, 20, 3, 0, 0, 0, time.UTC)
	if err := members.Remove(ctx, c.ID, other.ID, at, "never-used-token-xxxxxx"); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("remove a non-member = %v, want ErrNotFound", err)
	}
	if err := members.Remove(ctx, c.ID, owner.ID, at, "never-used-token-xxxxxx"); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("remove the owner = %v, want ErrNotFound", err)
	}
	var token string
	db.Gorm().Raw("SELECT invite_token FROM clubs WHERE id = ?", c.ID).Scan(&token)
	if token != c.InviteToken {
		t.Fatalf("token changed by a failed removal: %q", token)
	}

	newToken := utils.NewPublicID()
	if err := members.Remove(ctx, c.ID, friend.ID, at, newToken); err != nil {
		t.Fatal(err)
	}
	db.Gorm().Raw("SELECT invite_token FROM clubs WHERE id = ?", c.ID).Scan(&token)
	if token != newToken {
		t.Fatalf("token = %q, want the new one", token)
	}
	if list, _ := members.ListActive(ctx, c.ID); len(list) != 1 {
		t.Fatalf("%d active after removal, want 1", len(list))
	}
	if _, err := clubs.FindForMember(ctx, c.PublicID, friend.ID, day); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("removed member still finds the club: %v", err)
	}
}
