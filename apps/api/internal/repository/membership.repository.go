package repository

import (
	"context"
	"errors"
	"time"

	"tiny-habit-club/api/models"
	"tiny-habit-club/api/models/composeModel"
)

// ErrClubGone is returned when a write into a club fails because the club was
// deleted meanwhile (US-5.3): the insert waited on the club row that
// DeleteClub locked, then hit the club_id foreign key.
var ErrClubGone = errors.New("club deleted")

// ErrFileGone is returned when a check-in's photo row was deleted before the
// check-in was inserted (the sweep of unused uploads, task 032): the insert
// hit the file_id foreign key.
var ErrFileGone = errors.New("file deleted")

// MembershipRepository changes who is in a club (F5). Rows of club_members
// are never deleted: leaving or being removed sets left_at and joining again
// adds a new row, so history stays and a returning member starts over
// (BR-M6, E13).
type MembershipRepository interface {
	// Leave sets left_at on userID's active membership of clubID. Only a
	// member row is touched, never the owner's (BR-M4). ErrNotFound when there
	// is no such active member row (already left, never joined, or owner).
	Leave(ctx context.Context, clubID, userID uint, at time.Time) error
	// ListActive returns the active members, owner first, then by latest join.
	// Same row shape as progressRepository.ActiveMembers; the order differs.
	ListActive(ctx context.Context, clubID uint) ([]composeModel.Member, error)
	// FindActive returns the active membership of the user with this public
	// id, or ErrNotFound.
	FindActive(ctx context.Context, clubID uint, userPublicID string) (*models.ClubMember, error)
	// Remove ends a member's membership like Leave and, if newInviteToken is
	// not "", replaces the invite token in the same transaction (US-5.2 AC4).
	// ErrNotFound (and no reset) when there is no active member row.
	Remove(ctx context.Context, clubID, userID uint, at time.Time, newInviteToken string) error
	// DeleteClub deletes the club with every row that belongs to it in one
	// transaction (US-5.3 AC2): members, goal history and check-ins go by
	// ON DELETE CASCADE, and the files of those check-ins are deleted too. It
	// queues those photos for deletion in the same transaction (E21, task
	// 032). ErrNotFound if the club no longer exists.
	DeleteClub(ctx context.Context, clubID uint, at time.Time) error
}
