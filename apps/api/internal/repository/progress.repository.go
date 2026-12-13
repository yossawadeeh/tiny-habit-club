package repository

import (
	"context"
	"time"

	"tiny-habit-club/api/models"
	"tiny-habit-club/api/models/composeModel"
)

// ProgressRepository reads what the progress engine needs (F7). Each method is
// one query whatever the number of clubs or members (US-7.1 AC5: 30 members).
type ProgressRepository interface {
	// Goals returns each club's goal history, oldest first.
	Goals(ctx context.Context, clubIDs []uint) (map[uint][]models.ClubGoal, error)
	// ActiveMembers returns the club's active members (left_at IS NULL) with
	// their latest join.
	ActiveMembers(ctx context.Context, clubID uint) ([]composeModel.Member, error)
	// CheckIns returns check-ins in clubIDs by userIDs dated on or after since.
	CheckIns(ctx context.Context, clubIDs, userIDs []uint, since time.Time) ([]models.CheckIn, error)
	// Memberships returns the user with userPublicID and every join of theirs
	// in the club, left ones included, oldest first (history, E13).
	// ErrNotFound when the user never joined the club.
	Memberships(ctx context.Context, clubID uint, userPublicID string) (*composeModel.MemberJoins, error)
	// CheckedInCounts returns, per club, how many active members checked in on day.
	CheckedInCounts(ctx context.Context, clubIDs []uint, day time.Time) (map[uint]int, error)
}
