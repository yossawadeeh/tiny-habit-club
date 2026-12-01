package repository

import (
	"context"
	"time"

	"tiny-habit-club/api/models"
)

// SessionRepository stores signed-in sessions.
type SessionRepository interface {
	Create(ctx context.Context, s *models.Session) error
	FindByPublicID(ctx context.Context, publicID string) (*models.Session, error)
	FindByRefreshHash(ctx context.Context, hash string) (*models.Session, error)
	// Touch sets last_used_at = at for an active session.
	Touch(ctx context.Context, id uint, at time.Time) error
	// RotateRefresh replaces the refresh token hash and sets last_used_at.
	RotateRefresh(ctx context.Context, id uint, newHash string, at time.Time) error
	// Revoke marks one session revoked. Revoking an already revoked session is a no-op.
	Revoke(ctx context.Context, id uint, at time.Time) error
	// RevokeAllExcept revokes every active session of the user except keepID
	// (keepID 0 = revoke all). Returns the revoked sessions' public IDs.
	RevokeAllExcept(ctx context.Context, userID, keepID uint, at time.Time) ([]string, error)
}

// LoginAttemptRepository tracks failed logins and lockouts per email.
type LoginAttemptRepository interface {
	RecordFailure(ctx context.Context, email string, at time.Time) error
	CountFailuresSince(ctx context.Context, email string, since time.Time) (int64, error)
	ClearFailures(ctx context.Context, email string) error
	// LockedUntil returns the lock end, or nil when the email has no lock.
	LockedUntil(ctx context.Context, email string) (*time.Time, error)
	SetLock(ctx context.Context, email string, until time.Time) error
	ClearLock(ctx context.Context, email string) error
}
