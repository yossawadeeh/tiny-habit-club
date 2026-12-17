// Package storage talks to S3-compatible object storage (AWS S3 in prod, an
// S3-compatible server in dev/test). Objects are private; clients read them
// only through short-lived presigned URLs (ADR 0001).
package storage

import (
	"context"
	"time"
)

// DeleteFailure is a key DeleteMany could not delete and why: the storage's
// code and message ("AccessDenied: ...") or the error of the whole call.
type DeleteFailure struct {
	Key    string
	Reason string
}

// Object is a stored object's key and when it was last written.
type Object struct {
	Key          string
	LastModified time.Time
}

// Storage stores private objects.
type Storage interface {
	Put(ctx context.Context, key string, data []byte, contentType string) error
	// Delete removes key. Deleting a missing key is not an error.
	Delete(ctx context.Context, key string) error
	// DeleteMany removes keys with as few calls as possible (at most 1000 keys
	// per call). failed lists the keys that may still exist, with why: those
	// the storage refused, and every key of a call that failed as a whole (err
	// is then that call's error). Missing keys are not failures.
	DeleteMany(ctx context.Context, keys []string) (failed []DeleteFailure, err error)
	// List returns every object whose key starts with prefix.
	List(ctx context.Context, prefix string) ([]Object, error)
	// PresignGet returns a URL that can read key until ttl passes.
	PresignGet(ctx context.Context, key string, ttl time.Duration) (string, error)
}
