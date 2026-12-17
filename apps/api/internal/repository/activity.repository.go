package repository

import (
	"context"

	"tiny-habit-club/api/models"
	"tiny-habit-club/api/models/composeModel"
)

// ActivityRepository stores the club's activity feed (task 021, US-9.1).
// Writes happen inside the change's transaction, after
// ClubStreamEventRepository.LockClub, so a club's ids grow in commit order.
type ActivityRepository interface {
	// Create adds an item and sets a.ID.
	Create(ctx context.Context, a *models.Activity) error
	// CheckInActivityID is the id of the check-in's item, or ErrNotFound.
	CheckInActivityID(ctx context.Context, checkInID uint) (uint, error)
	// DeleteForCheckIn deletes the check-in's item and returns its id, or
	// ErrNotFound if it has none (US-6.3 AC2).
	DeleteForCheckIn(ctx context.Context, checkInID uint) (uint, error)
	// ReactionActivityID is the id of the reaction's item, or ErrNotFound
	// (a reaction to one's own check-in has none).
	ReactionActivityID(ctx context.Context, reactionID uint) (uint, error)
	// DeleteForReaction deletes the reaction's item and returns its id, or
	// ErrNotFound if it has none: taking a reaction back leaves no trace (US-9.1 AC1).
	DeleteForReaction(ctx context.Context, reactionID uint) (uint, error)
	// List returns up to limit items of the club, newest first, with
	// id < before (before 0 = from the newest). Each comes with the actor as
	// they are now and the check-in as it is now.
	List(ctx context.Context, clubID, before uint, limit int) ([]composeModel.ActivityItem, error)
	// Find returns one item of the club like List does, or ErrNotFound.
	Find(ctx context.Context, clubID, id uint) (*composeModel.ActivityItem, error)
}
