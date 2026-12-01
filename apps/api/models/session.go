package models

import "time"

// Session mirrors table sessions: one signed-in device.
type Session struct {
	ID               uint   `gorm:"primaryKey"`
	PublicID         string `gorm:"uniqueIndex;size:26"`
	UserID           uint
	RefreshTokenHash string
	UserAgent        string
	CreatedAt        time.Time
	LastUsedAt       time.Time
	RevokedAt        *time.Time
}

// LoginFailure mirrors table login_failures.
type LoginFailure struct {
	ID       uint `gorm:"primaryKey"`
	Email    string
	FailedAt time.Time
}

// LoginLock mirrors table login_locks.
type LoginLock struct {
	Email       string `gorm:"primaryKey"`
	LockedUntil time.Time
}
