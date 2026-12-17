package repository

import (
	"context"
	"errors"
	"time"

	"tiny-habit-club/api/models"
)

// ErrNotFound is returned when a lookup matches no row.
var ErrNotFound = errors.New("not found")

// ErrDuplicate is returned when an insert violates a unique constraint.
var ErrDuplicate = errors.New("duplicate")

// UserRepository stores users.
type UserRepository interface {
	Create(ctx context.Context, u *models.User) error
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	FindByID(ctx context.Context, id uint) (*models.User, error)
	UpdatePassword(ctx context.Context, id uint, hash string, at time.Time) error
	// ResetToTemporary sets an admin's temporary password, flags that the user
	// must change it and revokes all their sessions, all in one transaction
	// (US-12.1 AC3).
	ResetToTemporary(ctx context.Context, id uint, hash string, at time.Time) error
	UpdateDisplayName(ctx context.Context, id uint, name string, at time.Time) error
	// SetAvatarKey sets (or clears, with nil) the stored avatar object key and
	// queues the replaced object for deletion in the same transaction (task 032).
	SetAvatarKey(ctx context.Context, id uint, key *string, at time.Time) error
}
