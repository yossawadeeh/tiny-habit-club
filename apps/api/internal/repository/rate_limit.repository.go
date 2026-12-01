package repository

import (
	"context"
	"time"
)

// RateLimitRepository records per-user actions to enforce BR-L limits.
type RateLimitRepository interface {
	Record(ctx context.Context, userID uint, action string, at time.Time) error
	CountSince(ctx context.Context, userID uint, action string, since time.Time) (int64, error)
}
