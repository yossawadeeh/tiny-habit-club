package models

import "time"

// User mirrors table users (migration 20261202010000).
type User struct {
	ID                uint   `gorm:"primaryKey"`
	PublicID          string `gorm:"uniqueIndex;size:26"`
	Email             string
	PasswordHash      string
	DisplayName       string
	AvatarKey         *string
	PasswordChangedAt time.Time
	// MustChangePassword: logged in with an admin's temporary password (US-12.1 AC4).
	MustChangePassword bool
	CreatedAt          time.Time
	UpdatedAt          time.Time
}
