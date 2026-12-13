package usecase

import "context"

// MembershipUsecase is F5: leaving a club (US-5.1).
type MembershipUsecase interface {
	// Leave ends userID's membership of the club at once (BR-M6): every club
	// route answers CLUB_NOT_FOUND from the next request. Their check-ins stay.
	// The owner gets CLUB_OWNER_CANNOT_LEAVE (BR-M4); non-members and a second
	// leave get CLUB_NOT_FOUND.
	Leave(ctx context.Context, userID uint, clubPublicID string) error
}
