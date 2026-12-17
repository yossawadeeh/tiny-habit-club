package usecase_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/shared/utils"
	"tiny-habit-club/api/third-party/storage"
)

// hangingStorage blocks in DeleteMany and List until ctx is done, like a
// storage that stopped answering.
type hangingStorage struct{ *fakeStorage }

func (hangingStorage) DeleteMany(ctx context.Context, keys []string) ([]storage.DeleteFailure, error) {
	<-ctx.Done()
	out := make([]storage.DeleteFailure, len(keys))
	for i, k := range keys {
		out[i] = storage.DeleteFailure{Key: k, Reason: ctx.Err().Error()}
	}
	return out, ctx.Err()
}

func (hangingStorage) List(ctx context.Context, _ string) ([]storage.Object, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

// listCounter fails List for the prefixes in fail and counts every call.
type listCounter struct {
	*fakeStorage
	mu    sync.Mutex
	fail  map[string]bool
	calls map[string]int
}

func (l *listCounter) List(ctx context.Context, prefix string) ([]storage.Object, error) {
	l.mu.Lock()
	l.calls[prefix]++
	bad := l.fail[prefix]
	l.mu.Unlock()
	if bad {
		return nil, errors.New("ServiceUnavailable: down")
	}
	return l.fakeStorage.List(ctx, prefix)
}

func (l *listCounter) count(prefix string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.calls[prefix]
}

// syncClock is a clock a test can move while the worker reads it.
type syncClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *syncClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *syncClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

func queuedOutbox(t *testing.T, at time.Time) *fakeOutbox {
	t.Helper()
	outbox := newFakeOutbox()
	if err := outbox.Enqueue(context.Background(), []string{"checkins/a.jpg"}, models.DeletionClubDeleted, at); err != nil {
		t.Fatal(err)
	}
	return outbox
}

// A hung storage call cannot hold the outbox transaction for ever: the
// batch gives up after the timeout and the key stays queued.
func TestRunOnceGivesUpOnAHungStorage(t *testing.T) {
	clock := &utils.FixedClock{T: time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)}
	outbox := queuedOutbox(t, clock.T)
	worker := usecase.NewStorageCleanupUsecase(outbox, hangingStorage{newFakeStorage()}, clock, zap.NewNop())
	usecase.SetCleanupTiming(worker, 50*time.Millisecond, time.Hour)

	done := make(chan struct{})
	go func() { defer close(done); _, _ = worker.RunOnce(context.Background()) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("RunOnce did not give up on a hung storage")
	}
	if q := outbox.queued(); len(q) != 1 {
		t.Fatalf("queued = %v, want the key kept for a retry", q)
	}
}

func TestSweepGivesUpOnAHungList(t *testing.T) {
	clock := &utils.FixedClock{T: time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)}
	worker := usecase.NewStorageCleanupUsecase(newFakeOutbox(), hangingStorage{newFakeStorage()}, clock, zap.NewNop())
	usecase.SetCleanupTiming(worker, 50*time.Millisecond, time.Hour)
	start := time.Now()
	if err := worker.Sweep(context.Background()); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("sweep = %v, want a deadline error", err)
	}
	if time.Since(start) > 2*time.Second {
		t.Fatal("sweep did not give up on a hung List")
	}
}

// A failing sweep is retried an hour later, not every poll, and a failing
// prefix does not skip the others.
func TestAFailedSweepWaitsAnHourAndOtherPrefixesStillRun(t *testing.T) {
	clock := &syncClock{t: time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)}
	st := &listCounter{fakeStorage: newFakeStorage(), fail: map[string]bool{"checkins/": true}, calls: map[string]int{}}
	st.objects["avatars/u/stray.jpg"] = []byte("x") // the fake lists objects as written long ago
	outbox := newFakeOutbox()
	core, logs := observer.New(zap.InfoLevel)
	worker := usecase.NewStorageCleanupUsecase(outbox, st, clock, zap.New(core))
	usecase.SetCleanupTiming(worker, time.Second, 5*time.Millisecond)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); worker.Run(ctx) }()
	time.Sleep(100 * time.Millisecond) // many poll intervals
	if n := st.count("checkins/"); n != 1 {
		t.Fatalf("checkins/ listed %d times within an hour, want 1", n)
	}
	if n := st.count("avatars/"); n != 1 {
		t.Fatalf("avatars/ listed %d times, want 1 even though checkins/ failed", n)
	}
	if got := logs.FilterMessage("orphan storage object queued").All(); len(got) != 1 || got[0].ContextMap()["key"] != "avatars/u/stray.jpg" {
		t.Fatalf("queued logs = %+v, want the stray avatar", got)
	}
	if logs.FilterMessage("storage sweep failed").Len() != 1 {
		t.Fatalf("logs = %+v, want one sweep failure", logs.All())
	}

	clock.Advance(time.Hour)
	deadline := time.Now().Add(2 * time.Second)
	for st.count("checkins/") < 2 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	<-done
	if n := st.count("checkins/"); n != 2 {
		t.Fatalf("checkins/ listed %d times after an hour, want a retry", n)
	}
}

// Cancelling the context stops Run promptly, even mid-batch.
func TestRunStopsPromptlyWhenCancelled(t *testing.T) {
	clock := &utils.FixedClock{T: time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)}
	outbox := queuedOutbox(t, clock.T)
	worker := usecase.NewStorageCleanupUsecase(outbox, hangingStorage{newFakeStorage()}, clock, zap.NewNop())
	usecase.SetSweepPrefixes(worker, nil)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); worker.Run(ctx) }()
	time.Sleep(20 * time.Millisecond) // inside DeleteMany
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run did not return after the context was cancelled")
	}
}
