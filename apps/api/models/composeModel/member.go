package composeModel

import "time"

// Member is an active member of a club with the user's public profile.
type Member struct {
	UserID      uint
	PublicID    string
	DisplayName string
	AvatarKey   *string
	Role        string
	JoinedAt    time.Time // latest join (BR-S4)
}
