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

func newClub(ownerID uint, day time.Time) (*models.Club, *models.ClubGoal) {
	now := time.Now()
	return &models.Club{PublicID: utils.NewPublicID(), Name: "c", Emoji: "🌱", OwnerID: ownerID, StartDate: day, CreatedAt: now, UpdatedAt: now},
		&models.ClubGoal{GoalType: models.GoalWeekly, Target: 3, EffectiveFrom: day, CreatedAt: now}
}

func TestClubCreateListAndGoalSelection(t *testing.T) {
	db := openMigratedDB(t)
	users := repository.NewUserRepository(db)
	clubs := repository.NewClubRepository(db)
	ctx := context.Background()
	u := newUser("club-" + utils.NewPublicID() + "@x.com")
	if err := users.Create(ctx, u); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec("DELETE FROM clubs WHERE owner_id = ?", u.ID)
		db.Delete(&models.User{}, u.ID)
	})

	day := time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)
	c, g := newClub(u.ID, day)
	if err := clubs.CreateForOwner(ctx, c, g, time.Now(), 20); err != nil {
		t.Fatal(err)
	}
	// a pending goal starting Sunday 29 Nov
	if err := db.Create(&models.ClubGoal{ClubID: c.ID, GoalType: models.GoalDaily, Target: 1, EffectiveFrom: day.AddDate(0, 0, 4), CreatedAt: time.Now()}).Error; err != nil {
		t.Fatal(err)
	}

	list, err := clubs.ListForUser(ctx, u.ID, day)
	if err != nil || len(list) != 1 {
		t.Fatalf("list = %v %v", list, err)
	}
	s := list[0]
	if s.Role != models.RoleOwner || s.MemberCount != 1 || s.Goal.GoalType != models.GoalWeekly {
		t.Fatalf("summary = %+v", s)
	}
	if s.PendingGoal == nil || s.PendingGoal.GoalType != models.GoalDaily {
		t.Fatalf("pending goal = %+v", s.PendingGoal)
	}
	onSunday, err := clubs.FindForMember(ctx, c.PublicID, u.ID, day.AddDate(0, 0, 4))
	if err != nil || onSunday.Goal.GoalType != models.GoalDaily || onSunday.PendingGoal != nil {
		t.Fatalf("on Sunday the new goal is in force: %+v %v", onSunday, err)
	}
	if _, err := clubs.FindForMember(ctx, c.PublicID, u.ID+999999, day); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("non-member: %v", err)
	}
}

func TestClubLimitHoldsUnderConcurrentCreates(t *testing.T) {
	db := openMigratedDB(t)
	users := repository.NewUserRepository(db)
	clubs := repository.NewClubRepository(db)
	ctx := context.Background()
	u := newUser("race-" + utils.NewPublicID() + "@x.com")
	if err := users.Create(ctx, u); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec("DELETE FROM clubs WHERE owner_id = ?", u.ID)
		db.Delete(&models.User{}, u.ID)
	})
	day := time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)

	const limit, attempts = 3, 8
	var wg sync.WaitGroup
	errs := make(chan error, attempts)
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c, g := newClub(u.ID, day)
			errs <- clubs.CreateForOwner(ctx, c, g, time.Now(), limit)
		}()
	}
	wg.Wait()
	close(errs)
	ok, limited := 0, 0
	for err := range errs {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, repository.ErrMembershipLimit):
			limited++
		default:
			t.Fatalf("unexpected: %v", err)
		}
	}
	if ok != limit || limited != attempts-limit {
		t.Fatalf("ok=%d limited=%d, want %d and %d", ok, limited, limit, attempts-limit)
	}
}

func TestReplacePendingGoalKeepsHistoryAndOnlyOnePending(t *testing.T) {
	db := openMigratedDB(t)
	users := repository.NewUserRepository(db)
	clubs := repository.NewClubRepository(db)
	ctx := context.Background()
	u := newUser("goal-" + utils.NewPublicID() + "@x.com")
	if err := users.Create(ctx, u); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec("DELETE FROM clubs WHERE owner_id = ?", u.ID)
		db.Delete(&models.User{}, u.ID)
	})
	today := time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)
	c, g := newClub(u.ID, today.AddDate(0, 0, -10))
	if err := clubs.CreateForOwner(ctx, c, g, time.Now(), 20); err != nil {
		t.Fatal(err)
	}
	sunday := today.AddDate(0, 0, 4)
	for _, target := range []int{5, 6} {
		pg := &models.ClubGoal{GoalType: models.GoalWeekly, Target: target, EffectiveFrom: sunday, CreatedAt: time.Now()}
		if err := clubs.ReplacePendingGoal(ctx, c.ID, today, pg); err != nil {
			t.Fatalf("replace with %d: %v", target, err)
		}
	}
	var goals []models.ClubGoal
	db.Where("club_id = ?", c.ID).Order("effective_from").Find(&goals)
	if len(goals) != 2 || goals[0].Target != 3 || goals[1].Target != 6 {
		t.Fatalf("goals = %+v, want original + one pending (6)", goals)
	}
	if err := clubs.ReplacePendingGoal(ctx, c.ID, today, nil); err != nil {
		t.Fatal(err)
	}
	var n int64
	db.Model(&models.ClubGoal{}).Where("club_id = ?", c.ID).Count(&n)
	if n != 1 {
		t.Fatalf("after cancel %d goals, want 1 (history kept, pending removed)", n)
	}
}
