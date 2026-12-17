package repository

import (
	"context"
	"time"

	"tiny-habit-club/api/models"
)

// CheckInRepository stores check-ins (F6). Dates are calendar days already
// computed in the server timezone (BR-T).
type CheckInRepository interface {
	// CreateOnce inserts c unless the user already has a check-in in that club
	// on that day (BR-C1). It returns the stored row and whether it was created
	// here, so concurrent duplicates all get the same row back (US-6.1 AC2, E1).
	// ErrClubGone if the club was deleted meanwhile, ErrFileGone if its
	// photo's files row was.
	CreateOnce(ctx context.Context, c *models.CheckIn) (*models.CheckIn, bool, error)
	// FindOnDate returns the user's check-in in the club on day, or ErrNotFound.
	FindOnDate(ctx context.Context, clubID, userID uint, day time.Time) (*models.CheckIn, error)
	// FindInClub returns a check-in of the club by public ID, or ErrNotFound.
	FindInClub(ctx context.Context, clubID uint, publicID string) (*models.CheckIn, error)
	// UpdateMessage sets the message (nil = none) and when it was edited.
	UpdateMessage(ctx context.Context, id uint, message *string, editedAt time.Time) error
	// Delete removes the check-in and its file row in one transaction, for
	// good (US-6.3 AC2), and queues the photo object for deletion in that
	// same transaction (task 032).
	Delete(ctx context.Context, c *models.CheckIn, at time.Time) error
}
