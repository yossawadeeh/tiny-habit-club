package repository

import (
	"context"
	"time"
)

// MemberLastSeen is an active member of a club and when their last
// connection to it closed (nil = not seen yet).
type MemberLastSeen struct {
	UserID     uint
	PublicID   string
	LastSeenAt *time.Time
}

// PresenceRepository stores when members were last seen (task 042, F11,
// RT-W13) on their active membership row of club_members.
type PresenceRepository interface {
	// ActiveMembers lists the club's active members with their last seen.
	// Members who left are not in it (RT-W9).
	ActiveMembers(ctx context.Context, clubID uint) ([]MemberLastSeen, error)
	// SetLastSeen records at on userID's active membership of clubID unless a
	// later time is there already (writes may land out of order). A member
	// who left gets nothing: their row is not active any more.
	SetLastSeen(ctx context.Context, clubID, userID uint, at time.Time) error
}
