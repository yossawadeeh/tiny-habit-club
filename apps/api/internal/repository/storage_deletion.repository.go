package repository

import (
	"context"
	"time"

	"tiny-habit-club/api/models"
)

// StorageDeletionRepository is the outbox of storage objects to delete (task 032).
type StorageDeletionRepository interface {
	// Enqueue queues keys for deletion. Inside a transaction (repo.DB.InTx)
	// it commits or rolls back with it. A key already queued is kept as is.
	Enqueue(ctx context.Context, keys []string, reason string, at time.Time) error
	// ProcessDue locks up to limit rows that are due (skipping rows another
	// worker holds), hands their keys to del, removes the rows del did not
	// report as failed and pushes the failed ones back with backoff(attempts).
	// It returns how many rows it took.
	ProcessDue(ctx context.Context, now time.Time, limit int,
		del func(ctx context.Context, keys []string) (failed map[string]string),
		backoff func(attempts int) time.Duration) (int, error)
	// SweepUnusedFiles deletes files rows no check-in uses that were created
	// before olderThan and queues their objects, in one statement (ADR 0004).
	SweepUnusedFiles(ctx context.Context, olderThan, at time.Time) (int, error)
	// Unreferenced returns the keys no files row, avatar or queued deletion refers to.
	Unreferenced(ctx context.Context, keys []string) ([]string, error)
	// Pending returns the queued rows (for tests and checks).
	Pending(ctx context.Context, keys []string) ([]models.StorageDeletion, error)
}
