package usecase

import (
	"context"
	"time"

	"tiny-habit-club/api/models/composeModel"
)

// MemberView is one row of the club's member list.
type MemberView struct {
	Member    composeModel.Member
	JoinedOn  time.Time // the day of the latest join in the server timezone (BR-T)
	AvatarURL *string   // short-lived presigned URL, nil without a picture
	IsMe      bool
}

// MembershipUsecase is F5: the member list, leaving (US-5.1), removing
// members (US-5.2) and deleting the club (US-5.3).
type MembershipUsecase interface {
	// Leave ends userID's membership of the club at once (BR-M6): every club
	// route answers CLUB_NOT_FOUND from the next request, their open
	// real-time connections of the club end (MembershipRevoked) and the others'
	// streams get member.left (US-5.1 AC3). Their check-ins stay.
	// The owner gets CLUB_OWNER_CANNOT_LEAVE (BR-M4); non-members and a second
	// leave get CLUB_NOT_FOUND.
	Leave(ctx context.Context, userID uint, clubPublicID string) error
	// ListMembers returns the active members, owner first then by join time.
	// Any active member may call it; others get CLUB_NOT_FOUND.
	ListMembers(ctx context.Context, userID uint, clubPublicID string) ([]MemberView, error)
	// Remove ends another member's membership with the same outcome as
	// leaving (US-5.2 AC2; the others' streams get member.removed) and, if resetInvite, issues a new invite link in the
	// same transaction (AC4). Owner only (CLUB_OWNER_ONLY); the owner can't be
	// removed (CLUB_CANNOT_REMOVE_OWNER); someone not in the club is
	// MEMBER_NOT_FOUND. Returns the club as the owner now sees it.
	Remove(ctx context.Context, userID uint, clubPublicID, memberPublicID string, resetInvite bool) (*composeModel.ClubSummary, error)
	// DeleteClub permanently deletes the club and everything in it (US-5.3
	// AC2): every route of the club and its old invite link stop working.
	// typedName must equal the club name after utils.TrimText, code point for
	// code point ([C #39]), else CLUB_DELETE_NAME_MISMATCH. Owner only
	// (CLUB_OWNER_ONLY); others get CLUB_NOT_FOUND. The photos are deleted from
	// storage in the background after the commit; a failure there is logged as
	// an orphan and does not undo the delete (E21). Every open real-time
	// connection of the club ends after the commit (ClubDeleted, US-5.3 AC3).
	DeleteClub(ctx context.Context, userID uint, clubPublicID, typedName string) error
}
