package repository

import (
	"context"
	"time"

	"tiny-habit-club/api/models"
)

// Transactor runs fn in one database transaction (repo.DB.InTx): repository
// calls made with the ctx passed to fn join it.
type Transactor interface {
	InTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// ClubStreamEventRepository stores the replay log of club streams (task 020).
type ClubStreamEventRepository interface {
	// LockClub locks the club row until the transaction ends. Writers that log
	// an event take it before their change, so every write of a club, and the
	// club's deletion, queue in one order (no deadlock). ErrClubGone if the
	// club no longer exists.
	LockClub(ctx context.Context, clubID uint) error
	// Append adds an event with the club's next seq. Call inside the
	// transaction that made the change, after LockClub: the lock is held
	// until commit, so seq order is commit order.
	Append(ctx context.Context, clubID uint, typ string, payload []byte, at time.Time) (*models.ClubStreamEvent, error)
	// After returns up to limit events of the club with seq > seq, in order.
	After(ctx context.Context, clubID uint, seq int64, limit int) ([]models.ClubStreamEvent, error)
	// LastSeq is the seq of the club's latest event (0 = none yet).
	LastSeq(ctx context.Context, clubID uint) (int64, error)
	// DeleteBefore removes events written before cutoff, of every club.
	DeleteBefore(ctx context.Context, cutoff time.Time) (int64, error)
}
