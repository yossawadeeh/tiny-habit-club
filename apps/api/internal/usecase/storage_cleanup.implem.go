package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"

	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/shared/utils"
	"tiny-habit-club/api/third-party/storage"
)

const (
	cleanupBatch        = 1000 // keys per DeleteMany call (S3 limit)
	cleanupPollInterval = 30 * time.Second
	cleanupSweepEvery   = 24 * time.Hour
	// orphanMinAge keeps fresh uploads: a photo is uploaded before the
	// check-in that uses it, and an object is written before its row.
	orphanMinAge = 24 * time.Hour
	maxBackoff   = 6 * time.Hour
	// cleanupOpTimeout caps one batch (its transaction stays open while
	// storage deletes) and one bucket listing, so a hung storage call
	// cannot hold row locks or the worker for ever.
	cleanupOpTimeout = 2 * time.Minute
	// sweepRetryAfter is how long a failed sweep waits before trying again.
	sweepRetryAfter = time.Hour
)

// sweepPrefixes are the object key prefixes the app writes (check-in photos, avatars).
var sweepPrefixes = []string{"checkins/", "avatars/"}

type storageCleanupUsecase struct {
	outbox   repository.StorageDeletionRepository
	storage  storage.Storage
	clock    utils.Clock
	log      *zap.Logger
	prefixes []string
	timeout  time.Duration
	poll     time.Duration
}

// NewStorageCleanupUsecase returns the StorageCleanupUsecase.
func NewStorageCleanupUsecase(outbox repository.StorageDeletionRepository, st storage.Storage, clock utils.Clock, log *zap.Logger) StorageCleanupUsecase {
	return &storageCleanupUsecase{outbox: outbox, storage: st, clock: clock, log: log, prefixes: sweepPrefixes,
		timeout: cleanupOpTimeout, poll: cleanupPollInterval}
}

// cleanupBackoff doubles from a minute up to maxBackoff.
func cleanupBackoff(attempts int) time.Duration {
	d := time.Minute
	for i := 1; i < attempts && d < maxBackoff; i++ {
		d *= 2
	}
	return min(d, maxBackoff)
}

func (u *storageCleanupUsecase) RunOnce(ctx context.Context) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()
	return u.outbox.ProcessDue(ctx, u.clock.Now(), cleanupBatch, u.deleteKeys, cleanupBackoff)
}

// deleteKeys reports every key that may still exist, with why. Only storage
// keys are logged: no personal data (task 032 AC).
func (u *storageCleanupUsecase) deleteKeys(ctx context.Context, keys []string) map[string]string {
	failed, _ := u.storage.DeleteMany(ctx, keys) // every failure is in failed, with its reason
	out := make(map[string]string, len(failed))
	for _, f := range failed {
		out[f.Key] = f.Reason
		u.log.Warn("storage delete failed, will retry", zap.String("key", f.Key), zap.String("reason", f.Reason))
	}
	return out
}

func (u *storageCleanupUsecase) Sweep(ctx context.Context) error {
	now := u.clock.Now()
	cutoff := now.Add(-orphanMinAge)
	var errs []error
	if _, err := u.outbox.SweepUnusedFiles(ctx, cutoff, now); err != nil {
		errs = append(errs, fmt.Errorf("sweep unused files: %w", err))
	}
	return errors.Join(append(errs, u.sweepObjects(ctx, now, cutoff))...)
}

// sweepObjects queues objects under the app's prefixes written before cutoff
// that no row refers to. Each prefix is swept on its own: a failure in one
// does not skip the others.
func (u *storageCleanupUsecase) sweepObjects(ctx context.Context, now, cutoff time.Time) error {
	var errs []error
	for _, prefix := range u.prefixes {
		if err := u.sweepPrefix(ctx, prefix, now, cutoff); err != nil {
			errs = append(errs, fmt.Errorf("sweep %s: %w", prefix, err))
		}
	}
	return errors.Join(errs...)
}

func (u *storageCleanupUsecase) sweepPrefix(ctx context.Context, prefix string, now, cutoff time.Time) error {
	listCtx, cancel := context.WithTimeout(ctx, u.timeout)
	objects, err := u.storage.List(listCtx, prefix)
	cancel()
	if err != nil {
		return err
	}
	var old []string
	for _, o := range objects {
		if o.LastModified.Before(cutoff) {
			old = append(old, o.Key)
		}
	}
	for start := 0; start < len(old); start += cleanupBatch {
		batch := old[start:min(start+cleanupBatch, len(old))]
		orphans, err := u.outbox.Unreferenced(ctx, batch)
		if err != nil {
			return err
		}
		if err := u.outbox.Enqueue(ctx, orphans, models.DeletionOrphanObject, now); err != nil {
			return err
		}
		for _, k := range orphans {
			u.log.Info("orphan storage object queued", zap.String("key", k))
		}
	}
	return nil
}

func (u *storageCleanupUsecase) Run(ctx context.Context) {
	tick := time.NewTicker(u.poll)
	defer tick.Stop()
	var nextSweep time.Time // zero: sweep at start
	for {
		if now := u.clock.Now(); !now.Before(nextSweep) {
			// A failed sweep waits an hour, not one poll interval, before
			// trying again.
			if u.safely(ctx, "storage sweep failed", u.Sweep) {
				nextSweep = now.Add(cleanupSweepEvery)
			} else {
				nextSweep = now.Add(sweepRetryAfter)
			}
		}
		if ctx.Err() != nil {
			return
		}
		u.safely(ctx, "storage cleanup failed", u.drain)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// drain runs batches until the due rows are gone.
func (u *storageCleanupUsecase) drain(ctx context.Context) error {
	for ctx.Err() == nil {
		n, err := u.RunOnce(ctx)
		if err != nil || n < cleanupBatch {
			return err
		}
	}
	return nil
}

// safely runs fn and logs an error or a panic: the worker must keep going
// and must not stop the API.
func (u *storageCleanupUsecase) safely(ctx context.Context, msg string, fn func(context.Context) error) (ok bool) {
	defer func() {
		if r := recover(); r != nil {
			u.log.Error(msg, zap.Any("panic", r))
			ok = false
		}
	}()
	if err := fn(ctx); err != nil {
		if ctx.Err() == nil {
			u.log.Error(msg, zap.Error(err))
		}
		return false
	}
	return true
}
