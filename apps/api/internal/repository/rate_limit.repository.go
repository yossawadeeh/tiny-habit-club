package repository

import (
	"context"
	"time"
)

// RateLimitRepository records per-user actions to enforce BR-L limits.
type RateLimitRepository interface {
	Record(ctx context.Context, userID uint, action string, at time.Time) error
	CountSince(ctx context.Context, userID uint, action string, since time.Time) (int64, error)
	// Consume records the action at `at` only if fewer than limit were
	// recorded after since, and reports whether it did. Count and insert run
	// under a per-user, per-action lock, so parallel requests can't both
	// squeeze into the last slot.
	Consume(ctx context.Context, userID uint, action string, since time.Time, limit int64, at time.Time) (bool, error)
	// ConsumeOnSuccess is Consume for limits that count only successful
	// actions: under the same lock it runs fn and records the action only if
	// fn returns nil. fn runs inside the transaction, so repositories it calls
	// with ctx join it. allowed=false means the limit was reached and fn did
	// not run.
	ConsumeOnSuccess(ctx context.Context, userID uint, action string, since time.Time, limit int64, at time.Time,
		fn func(ctx context.Context) error) (allowed bool, err error)
}
