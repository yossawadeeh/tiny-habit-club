package models

import "time"

// File purposes.
const FilePurposeCheckIn = "checkin"

// File mirrors table files: an uploaded, processed image in object storage
// (ADR 0004). It is "unused" until a check-in points at it.
type File struct {
	ID          uint   `gorm:"primaryKey"`
	PublicID    string `gorm:"uniqueIndex;size:26"`
	OwnerID     uint
	Purpose     string
	StorageKey  string
	ContentType string
	SizeBytes   int
	Width       int
	Height      int
	CreatedAt   time.Time
}
