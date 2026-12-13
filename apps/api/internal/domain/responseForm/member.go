package responseForm

// ClubMemberResponse is one active member in the club's member list (US-5.2).
// It is the shared MemberResponse (id, displayName, avatarUrl, isMe) plus
// role and the join day.
type ClubMemberResponse struct {
	MemberResponse
	Role string `json:"role" enum:"owner,member"`
	// JoinedOn is the day of the latest join in the server timezone (BR-T).
	JoinedOn string `json:"joinedOn" example:"2026-11-02"`
}
