package models

import "time"

// CheckIn mirrors table check_ins: one row per member, club and day (BR-C1).
type CheckIn struct {
	ID          uint   `gorm:"primaryKey"`
	PublicID    string `gorm:"uniqueIndex;size:26"`
	ClubID      uint
	UserID      uint
	CheckDate   time.Time `gorm:"type:date"`
	Message     *string
	IsBackdated bool
	FileID      *uint // the photo, if any (US-6.1 AC1)
	EditedAt    *time.Time
	CreatedAt   time.Time
}
