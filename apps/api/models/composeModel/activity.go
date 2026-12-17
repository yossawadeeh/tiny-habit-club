package composeModel

import "tiny-habit-club/api/models"

// ActivityItem is one feed item with what the feed shows of it: the actor's
// current profile and, for a check-in, the check-in as it is now (latest
// message, edited or not, photo).
type ActivityItem struct {
	Activity models.Activity
	Actor    ActivityActor
	CheckIn  *models.CheckIn // nil unless Activity.Type is models.ActivityCheckIn
	// Reaction is what a reaction item is about, nil for other types.
	Reaction *ActivityReaction
}

// ActivityReaction is a reaction item as it is now: the emoji (changing it
// edits the item) and whose check-in it was given to.
type ActivityReaction struct {
	Emoji           string
	CheckInPublicID string
	OwnerUserID     uint
	OwnerPublicID   string
	OwnerName       string
}

// ReactionRow is one reaction with the member who gave it, as they are now
// (members who left keep theirs, BR-M6).
type ReactionRow struct {
	CheckInID   uint
	UserID      uint
	PublicID    string
	DisplayName string
	Emoji       string
}

// ActivityActor is the user who did an activity, as they are now.
type ActivityActor struct {
	UserID      uint
	PublicID    string
	DisplayName string
	AvatarKey   *string
	// Active: still a member of the club. A member who left or was removed
	// keeps their items, shown with "ออกจาก Club แล้ว" (US-5.1 AC4).
	Active bool
}
