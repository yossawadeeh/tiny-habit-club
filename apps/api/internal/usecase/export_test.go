package usecase

import (
	"context"
	"time"
)

// SetSweepPrefixes limits which key prefixes Sweep lists (tests share a bucket).
func SetSweepPrefixes(uc StorageCleanupUsecase, prefixes []string) {
	uc.(*storageCleanupUsecase).prefixes = prefixes
}

// CleanupBackoff exposes the retry backoff for tests.
var CleanupBackoff = cleanupBackoff

// SweepObjects runs only the bucket part of Sweep (the files part is global).
func SweepObjects(ctx context.Context, uc StorageCleanupUsecase) error {
	u := uc.(*storageCleanupUsecase)
	now := u.clock.Now()
	return u.sweepObjects(ctx, now, now.Add(-orphanMinAge))
}

// SetCleanupTiming shortens the per-call storage timeout and the poll interval for tests.
func SetCleanupTiming(uc StorageCleanupUsecase, timeout, poll time.Duration) {
	u := uc.(*storageCleanupUsecase)
	u.timeout, u.poll = timeout, poll
}

// SetStreamTicker replaces the heartbeat ticker so tests tick by hand.
func SetStreamTicker(uc ClubStreamUsecase, f func(time.Duration) (<-chan time.Time, func())) {
	uc.(*clubStreamUsecase).newTicker = f
}

// SetSocketTiming replaces the ping ticker and the pong timer so tests drive
// the heartbeat by hand.
func SetSocketTiming(uc ClubSocketUsecase, ticker func(time.Duration) (<-chan time.Time, func()),
	after func(time.Duration) <-chan time.Time) {
	u := uc.(*clubSocketUsecase)
	u.newTicker, u.after = ticker, after
}

// SetSocketCheckTimeout shortens how long a heartbeat's session and
// membership check may take.
func SetSocketCheckTimeout(uc ClubSocketUsecase, d time.Duration) {
	uc.(*clubSocketUsecase).checkTimeout = d
}
