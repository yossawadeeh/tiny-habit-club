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
