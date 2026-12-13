package composeModel

import "tiny-habit-club/api/models"

// MemberJoins is a user's public profile with every join of one club, the
// ones they left included (club_members keeps one row per join, E13).
type MemberJoins struct {
	UserID      uint
	PublicID    string
	DisplayName string
	AvatarKey   *string
	Joins       []models.ClubMember // oldest first
}

// Active is the open join, if the user is still a member.
func (m *MemberJoins) Active() *models.ClubMember {
	for i := range m.Joins {
		if m.Joins[i].LeftAt == nil {
			return &m.Joins[i]
		}
	}
	return nil
}
