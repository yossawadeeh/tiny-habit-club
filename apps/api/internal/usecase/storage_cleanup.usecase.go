package usecase

import "context"

// StorageCleanupUsecase deletes storage objects nothing refers to any more
// (E21, task 032): the outbox rows written when data is deleted, plus a
// periodic sweep for unused uploads and objects without a row.
type StorageCleanupUsecase interface {
	// RunOnce deletes up to one batch of due objects and returns how many
	// outbox rows it handled. Failed keys stay queued with a backoff.
	RunOnce(ctx context.Context) (int, error)
	// Sweep queues unused uploads and bucket objects no row refers to that
	// are older than a day.
	Sweep(ctx context.Context) error
	// Run works until ctx is done: drains the outbox every poll interval and
	// sweeps once a day. It never panics.
	Run(ctx context.Context)
}
