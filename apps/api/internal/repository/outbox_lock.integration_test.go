//go:build integration

package repository_test

import (
	"context"
	"testing"

	"tiny-habit-club/api/internal/repo"
)

// lockOutbox serializes tests that run the storage cleanup worker: the
// outbox is one queue shared by test packages running at the same time, and
// a worker takes every due row. Rows these tests queue only exist while the
// lock is held; rows other tests queue are due at real dates, after every
// clock the locked tests use. Released when the test ends.
func lockOutbox(t *testing.T, db *repo.DB) {
	t.Helper()
	sqlDB, err := db.Gorm().DB()
	if err != nil {
		t.Fatal(err)
	}
	conn, err := sqlDB.Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(context.Background(), "SELECT pg_advisory_lock(32032)"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = conn.ExecContext(context.Background(), "SELECT pg_advisory_unlock(32032)")
		_ = conn.Close()
	})
}
