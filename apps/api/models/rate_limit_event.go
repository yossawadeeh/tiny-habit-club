package models

import "time"

// RateLimitEvent mirrors table rate_limit_events.
type RateLimitEvent struct {
	ID        uint `gorm:"primaryKey"`
	UserID    uint
	Action    string
	CreatedAt time.Time
}
