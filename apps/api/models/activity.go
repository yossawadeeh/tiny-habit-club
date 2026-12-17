package models

import "time"

// Activity types of the club feed (US-9.1 AC1). Task 021 writes check-ins;
// member and club events (022) and reactions (023) add their own types.
const (
	// ActivityCheckIn: a check-in, backdated ones included. One per check-in;
	// editing its message does not add another (US-6.1 AC1.4) and cancelling
	// it deletes the row (US-6.3 AC2).
	ActivityCheckIn = "checkin"
)

// Activity mirrors table activities: one item of a club's permanent feed.
// Rows are written in the same transaction as the change, under the club
// row's lock (ClubEventLog.Record), so a club's ids grow in commit order and
// can be used as the feed's cursor.
type Activity struct {
	ID        uint `gorm:"primaryKey"`
	ClubID    uint
	ActorID   uint // the user who did it
	Type      string
	CheckInID *uint // ActivityCheckIn: the check-in; its current data is shown
	CreatedAt time.Time
}
