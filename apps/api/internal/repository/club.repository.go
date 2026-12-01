package repository

import (
	"context"
	"errors"
	"time"

	"tiny-habit-club/api/models"
	"tiny-habit-club/api/models/composeModel"
)

// ErrMembershipLimit: the user is already an active member of the maximum number of clubs.
var ErrMembershipLimit = errors.New("membership limit reached")

// ClubRepository stores clubs, memberships and goal history.
type ClubRepository interface {
	// CreateForOwner inserts the club, its first goal and the owner's membership
	// in one transaction. The user's row is locked so concurrent requests can't
	// exceed maxClubs (BR-M3).
	CreateForOwner(ctx context.Context, c *models.Club, g *models.ClubGoal, joinedAt time.Time, maxClubs int) error
	// ListForUser returns the user's active clubs with the goal in force on today.
	ListForUser(ctx context.Context, userID uint, today time.Time) ([]composeModel.ClubSummary, error)
	// FindForMember returns the club if userID is an active member, else ErrNotFound.
	FindForMember(ctx context.Context, clubPublicID string, userID uint, today time.Time) (*composeModel.ClubSummary, error)
	// UpdateInfo changes name, description and emoji.
	UpdateInfo(ctx context.Context, clubID uint, name string, description *string, emoji string, at time.Time) error
	// ReplacePendingGoal removes goals starting after today and, if g is not
	// nil, adds g as the single pending goal — in one transaction.
	ReplacePendingGoal(ctx context.Context, clubID uint, today time.Time, g *models.ClubGoal) error
}
