package repository

import (
	"context"
	"errors"
	"time"

	"tiny-habit-club/api/models"
	"tiny-habit-club/api/models/composeModel"
)

// ErrClubFull: the club already has the maximum number of members (BR-M2).
var ErrClubFull = errors.New("club full")

// ErrAlreadyMember: the user is already an active member of the club.
var ErrAlreadyMember = errors.New("already a member")

// ErrMembershipLimit: the user is already an active member of the maximum number of clubs.
var ErrMembershipLimit = errors.New("membership limit reached")

// ClubRepository stores clubs, memberships and goal history.
type ClubRepository interface {
	// CreateForOwner inserts the club, its first goal and the owner's membership
	// in one transaction. The user's row is locked so concurrent requests can't
	// exceed maxClubs (BR-M3).
	CreateForOwner(ctx context.Context, c *models.Club, g *models.ClubGoal, joinedAt time.Time, maxClubs int) error
	// ListForUser returns the user's active clubs with the goal in force on today.
	ListForUser(ctx context.Context, userID uint, today time.Time) ([]composeModel.ClubSummary, error)
	// FindForMember returns the club if userID is an active member, else ErrNotFound.
	FindForMember(ctx context.Context, clubPublicID string, userID uint, today time.Time) (*composeModel.ClubSummary, error)
	// UpdateInfo changes name, description and emoji.
	UpdateInfo(ctx context.Context, clubID uint, name string, description *string, emoji string, at time.Time) error
	// ReplacePendingGoal removes goals starting after today and, if g is not
	// nil, adds g as the single pending goal — in one transaction.
	// ErrClubGone if the club was deleted meanwhile.
	ReplacePendingGoal(ctx context.Context, clubID uint, today time.Time, g *models.ClubGoal) error
	// FindByInviteToken returns the club and its active member count, or ErrNotFound.
	FindByInviteToken(ctx context.Context, token string, today time.Time) (*composeModel.ClubSummary, error)
	// MemberClubID is the club's id if userID is an active member of it, else
	// ErrNotFound. A lighter FindForMember for checks that need only the id.
	MemberClubID(ctx context.Context, clubPublicID string, userID uint) (uint, error)
	// IsActiveMember reports whether userID is an active member of clubID.
	IsActiveMember(ctx context.Context, clubID, userID uint) (bool, error)
	// Join adds userID as a member in one transaction that locks the club row
	// (so concurrent joins can't exceed maxMembers, US-4.3 AC8) and then the
	// user row (maxClubs, BR-M3). Errors: ErrAlreadyMember, ErrClubFull,
	// ErrMembershipLimit, ErrNotFound.
	Join(ctx context.Context, clubID, userID uint, inviteToken string, at time.Time, maxMembers, maxClubs int) error
	// SetInviteToken replaces the invite token; the old link stops working at once.
	SetInviteToken(ctx context.Context, clubID uint, token string, at time.Time) error
}
