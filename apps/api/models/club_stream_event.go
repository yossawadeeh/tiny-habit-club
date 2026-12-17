package models

import "time"

// Club stream event types (task 020). Payloads carry IDs only: the client
// refetches the data from the API (real-time is a notification channel).
const (
	StreamCheckInCreated = "checkin.created"
	StreamCheckInUpdated = "checkin.updated"
	StreamCheckInDeleted = "checkin.deleted"
)

// ClubStreamEvent mirrors table club_stream_events: one event of a club's
// real-time stream, kept for 24 hours so a client that reconnects can get
// what it missed (RT-S3, RT-S4).
type ClubStreamEvent struct {
	ID        uint `gorm:"primaryKey"`
	ClubID    uint
	Seq       int64
	Type      string
	Payload   []byte `gorm:"type:jsonb"`
	CreatedAt time.Time
}
