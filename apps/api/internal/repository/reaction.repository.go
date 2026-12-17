package repository

import (
	"context"

	"tiny-habit-club/api/models"
	"tiny-habit-club/api/models/composeModel"
)

// ReactionRepository stores reactions to check-ins (F8, BR-R): one row per
// member per check-in, enforced by a unique key. Writes happen inside
// ClubEventLog.Record, under the club row's lock (task 023).
type ReactionRepository interface {
	// Find returns the user's reaction to the check-in, or ErrNotFound.
	Find(ctx context.Context, checkInID, userID uint) (*models.Reaction, error)
	// Upsert sets the user's reaction to the check-in: inserts it or, if the
	// user already has one, changes its emoji. Concurrent calls end with one
	// row. It sets r.ID. ErrNotFound if the check-in is gone.
	Upsert(ctx context.Context, r *models.Reaction) error
	// Delete removes the user's reaction to the check-in, or ErrNotFound if
	// there is none.
	Delete(ctx context.Context, checkInID, userID uint) error
	// ListForCheckIns returns every reaction to the check-ins, oldest first,
	// with who gave it (name as it is now).
	ListForCheckIns(ctx context.Context, checkInIDs []uint) ([]composeModel.ReactionRow, error)
}
