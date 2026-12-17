package usecase

import (
	"context"

	"tiny-habit-club/api/models/composeModel"
)

// ActivityPageSize is how many feed items a page has (US-9.1 AC2).
const ActivityPageSize = 30

// ActivityView is one feed item as the viewer sees it.
type ActivityView struct {
	Item      composeModel.ActivityItem
	AvatarURL *string // the actor's picture now, short-lived presigned URL; nil without one
	// Reactions are a check-in item's reactions: per emoji who gave it, and
	// mine (US-8.1 AC6). Empty for other types.
	Reactions ReactionSummary
	// OwnerIsMe: a reaction item is about my check-in.
	OwnerIsMe bool
	IsMe      bool
	// HasLeft: the actor is no longer a member ("ออกจาก Club แล้ว", US-5.1 AC4).
	HasLeft bool
}

// ActivityPage is one page of the feed, newest first. NextBefore is the
// cursor of the next (older) page, 0 when there is none.
type ActivityPage struct {
	Items      []ActivityView
	NextBefore uint
}

// ActivityUsecase is the club's activity feed (F9, US-9.1). Active members
// only (CLUB_NOT_FOUND otherwise); every member sees every item of the club,
// from before they joined too (AC8, E13).
type ActivityUsecase interface {
	// List returns a page of ActivityPageSize items older than before
	// ("" = the newest page). The cursor is an item id: new items arriving
	// while scrolling never shift a page (no repeats, no gaps). A cursor that
	// is not a positive integer is ACTIVITY_CURSOR_INVALID.
	List(ctx context.Context, userID uint, clubPublicID, before string) (*ActivityPage, error)
	// Get returns one item, for a client that heard about it on the stream;
	// ACTIVITY_NOT_FOUND if it is not (or no longer) in the club.
	Get(ctx context.Context, userID uint, clubPublicID, activityID string) (*ActivityView, error)
}
