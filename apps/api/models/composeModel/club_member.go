package composeModel

import "time"

// ClubMemberSummary is one active member of a club with what the member list shows.
type ClubMemberSummary struct {
	UserID       uint
	UserPublicID string
	DisplayName  string
	AvatarKey    *string
	Role         string
	JoinedAt     time.Time // the latest join
}
