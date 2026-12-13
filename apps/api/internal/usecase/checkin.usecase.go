package usecase

import (
	"context"
	"time"

	"tiny-habit-club/api/models"
)

// CreateCheckInInput is one check-in (US-6.1).
type CreateCheckInInput struct {
	// Date is the day the member started checking in, as "2006-01-02" from the
	// server's own "today" when the check-in sheet opened (E19). "" = today.
	Date    string
	Message string
	// FileID is an uploaded photo (POST /api/files, ADR 0004), "" = none. It
	// must be the member's own check-in photo that nothing uses yet.
	FileID string
}

// TodayCheckIn is the server's today and the member's check-in on it, if any,
// plus yesterday for the backdate bar (PRD 6.2).
type TodayCheckIn struct {
	Today   time.Time
	CheckIn *models.CheckIn
	// Yesterday can be checked in until the end of Today (BR-C3) if CanBackdate:
	// it is on or after both the club's start and the member's latest join (US-6.2 AC2).
	Yesterday        time.Time
	CanBackdate      bool
	YesterdayCheckIn *models.CheckIn
}

// CheckInUsecase is F6. Every method first checks that userID is an active
// member of the club; otherwise CLUB_NOT_FOUND.
type CheckInUsecase interface {
	// Today returns the server's date (BR-T) and the member's check-in on it.
	Today(ctx context.Context, userID uint, clubPublicID string) (*TodayCheckIn, error)
	// Create checks in. Checking in again on the same day returns the existing
	// check-in unchanged and created=false (BR-C1, US-6.1 AC2, E1).
	Create(ctx context.Context, userID uint, clubPublicID string, in CreateCheckInInput) (c *models.CheckIn, created bool, err error)
	// EditMessage changes or removes the message of the member's own check-in
	// (US-6.1 AC1.4). The photo can't be changed.
	EditMessage(ctx context.Context, userID uint, clubPublicID, checkInPublicID, message string) (*models.CheckIn, error)
	// Cancel deletes the member's own check-in, and its photo, for good while
	// BR-C4 allows it.
	Cancel(ctx context.Context, userID uint, clubPublicID, checkInPublicID string) error
	// PhotoURL returns a short-lived presigned URL for any member's check-in
	// photo (AC1.6). Membership is checked on every call (E20).
	PhotoURL(ctx context.Context, userID uint, clubPublicID, checkInPublicID string) (string, error)
}
