//go:build integration

package repository_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/shared/utils"
)

func TestCheckInConcurrentDuplicatesMakeOneRowE1(t *testing.T) {
	db := openMigratedDB(t)
	users := repository.NewUserRepository(db)
	clubs := repository.NewClubRepository(db)
	checkIns := repository.NewCheckInRepository(db)
	ctx := context.Background()

	u := newUser("checkin-" + utils.NewPublicID() + "@x.com")
	if err := users.Create(ctx, u); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec("DELETE FROM clubs WHERE owner_id = ?", u.ID)
		db.Delete(&models.User{}, u.ID)
	})
	bkk, _ := time.LoadLocation("Asia/Bangkok")
	// A Bangkok midnight is 17:00 the previous day in UTC: the DATE must still be the 25th.
	day := time.Date(2026, 11, 25, 0, 0, 0, 0, bkk)
	c, g := newClub(u.ID, day)
	if err := clubs.CreateForOwner(ctx, c, g, time.Now(), 20); err != nil {
		t.Fatal(err)
	}

	const n = 5
	ids := make([]string, n)
	createdCount := 0
	var mu sync.Mutex
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, created, err := checkIns.CreateOnce(ctx, &models.CheckIn{
				PublicID: utils.NewPublicID(), ClubID: c.ID, UserID: u.ID, CheckDate: day, CreatedAt: time.Now(),
			})
			if err != nil {
				t.Error(err)
				return
			}
			mu.Lock()
			defer mu.Unlock()
			ids[i] = got.PublicID
			if created {
				createdCount++
			}
		}()
	}
	wg.Wait()

	var rows int64
	db.Model(&models.CheckIn{}).Where("club_id = ?", c.ID).Count(&rows)
	if rows != 1 || createdCount != 1 {
		t.Fatalf("rows=%d created=%d, want 1 and 1", rows, createdCount)
	}
	for _, id := range ids {
		if id != ids[0] {
			t.Fatalf("requests got different check-ins: %v", ids)
		}
	}

	stored, err := checkIns.FindOnDate(ctx, c.ID, u.ID, day)
	if err != nil {
		t.Fatal(err)
	}
	if got := stored.CheckDate.Format("2006-01-02"); got != "2026-11-25" {
		t.Fatalf("stored date %s, want 2026-11-25", got)
	}
	if _, err := checkIns.FindOnDate(ctx, c.ID, u.ID, day.AddDate(0, 0, 1)); err != repository.ErrNotFound {
		t.Fatalf("next day: err=%v, want ErrNotFound", err)
	}
}
