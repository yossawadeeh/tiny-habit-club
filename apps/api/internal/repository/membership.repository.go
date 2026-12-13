package repository

import (
	"context"
	"time"
)

// MembershipRepository changes who is in a club (F5). Rows of club_members
// are never deleted: leaving sets left_at and joining again adds a new row,
// so history stays and a returning member starts over (BR-M6, E13).
type MembershipRepository interface {
	// Leave sets left_at on userID's active membership of clubID. Only a
	// member row is touched, never the owner's (BR-M4). ErrNotFound when there
	// is no such active member row (already left, never joined, or owner).
	Leave(ctx context.Context, clubID, userID uint, at time.Time) error
}
