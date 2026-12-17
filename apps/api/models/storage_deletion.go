package models

import "time"

// Reasons a storage object is queued for deletion.
const (
	DeletionClubDeleted      = "club_deleted"
	DeletionCheckInCancelled = "checkin_cancelled"
	DeletionAvatarReplaced   = "avatar_replaced"
	DeletionUnusedUpload     = "unused_upload"
	DeletionOrphanObject     = "orphan_object"
)

// StorageDeletion mirrors table storage_deletions: an object waiting to be
// removed from storage (task 032).
type StorageDeletion struct {
	ID            uint `gorm:"primaryKey"`
	StorageKey    string
	Reason        string
	Attempts      int
	LastError     *string
	CreatedAt     time.Time
	NextAttemptAt time.Time
}
