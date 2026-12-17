package composeModel

import "tiny-habit-club/api/models"

// ActivityItem is one feed item with what the feed shows of it: the actor's
// current profile and, for a check-in, the check-in as it is now (latest
// message, edited or not, photo).
type ActivityItem struct {
	Activity models.Activity
	Actor    ActivityActor
	CheckIn  *models.CheckIn // nil unless Activity.Type is models.ActivityCheckIn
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
