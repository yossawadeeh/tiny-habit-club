//go:build integration

package repository_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/shared/utils"
)

// BR-L: parallel requests must not slip past the limit (count and insert are
// one step under a per-user lock).
func TestRateLimitConsumeHoldsUnderParallelRequests(t *testing.T) {
	db := openMigratedDB(t)
	users := repository.NewUserRepository(db)
	limits := repository.NewRateLimitRepository(db)
	ctx := context.Background()
	u := newUser("ratelimit-" + utils.NewPublicID() + "@x.com")
	if err := users.Create(ctx, u); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec("DELETE FROM rate_limit_events WHERE user_id = ?", u.ID)
		db.Delete(&models.User{}, u.ID)
	})

	since := time.Now().Add(-time.Hour)
	var allowed atomic.Int32
	var wg sync.WaitGroup
	for range 40 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ok, err := limits.Consume(ctx, u.ID, "test_parallel", since, 30, time.Now())
			if err != nil {
				t.Error(err)
				return
			}
			if ok {
				allowed.Add(1)
			}
		}()
	}
	wg.Wait()
	if got := allowed.Load(); got != 30 {
		t.Fatalf("allowed %d of 40, want exactly 30", got)
	}
}

// Club creation counts only successful creates; parallel requests still stop
// at the limit, and a failed action is not recorded.
func TestRateLimitConsumeOnSuccessWithClubCreates(t *testing.T) {
	db := openMigratedDB(t)
	users := repository.NewUserRepository(db)
	clubs := repository.NewClubRepository(db)
	limits := repository.NewRateLimitRepository(db)
	ctx := context.Background()
	u := newUser("ratelimit-club-" + utils.NewPublicID() + "@x.com")
	if err := users.Create(ctx, u); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec("DELETE FROM clubs WHERE owner_id = ?", u.ID)
		db.Exec("DELETE FROM rate_limit_events WHERE user_id = ?", u.ID)
		db.Delete(&models.User{}, u.ID)
	})
	since := time.Now().Add(-time.Hour)

	failed, err := limits.ConsumeOnSuccess(ctx, u.ID, "test_club_create", since, 10, time.Now(),
		func(context.Context) error { return repository.ErrMembershipLimit })
	if err != repository.ErrMembershipLimit || failed {
		t.Fatalf("failing action: allowed=%v err=%v", failed, err)
	}

	var allowed atomic.Int32
	var wg sync.WaitGroup
	for range 15 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c, g := newClub(u.ID, time.Now())
			ok, err := limits.ConsumeOnSuccess(ctx, u.ID, "test_club_create", since, 10, time.Now(),
				func(ctx context.Context) error { return clubs.CreateForOwner(ctx, c, g, time.Now(), 20) })
			if err != nil {
				t.Error(err)
				return
			}
			if ok {
				allowed.Add(1)
			}
		}()
	}
	wg.Wait()
	var made int64
	db.Model(&models.Club{}).Where("owner_id = ?", u.ID).Count(&made)
	if allowed.Load() != 10 || made != 10 {
		t.Fatalf("allowed=%d clubs=%d, want 10 and 10 (the failed try doesn't count)", allowed.Load(), made)
	}
}
