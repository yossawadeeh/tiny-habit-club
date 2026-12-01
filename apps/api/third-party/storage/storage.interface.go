// Package storage talks to S3-compatible object storage (AWS S3 in prod, an
// S3-compatible server in dev/test). Objects are private; clients read them
// only through short-lived presigned URLs (ADR 0001).
package storage

import (
	"context"
	"time"
)

// Storage stores private objects.
type Storage interface {
	Put(ctx context.Context, key string, data []byte, contentType string) error
	// Delete removes key. Deleting a missing key is not an error.
	Delete(ctx context.Context, key string) error
	// PresignGet returns a URL that can read key until ttl passes.
	PresignGet(ctx context.Context, key string, ttl time.Duration) (string, error)
}
