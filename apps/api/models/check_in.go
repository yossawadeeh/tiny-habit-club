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
	EditedAt    *time.Time
	CreatedAt   time.Time
}
