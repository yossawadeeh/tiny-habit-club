package usecase

import "context"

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
