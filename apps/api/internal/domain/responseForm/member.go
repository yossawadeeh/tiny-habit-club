package responseForm

// ClubMemberResponse is one active member in the club's member list (US-5.2).
type ClubMemberResponse struct {
	UserID      string  `json:"userId" example:"01JD7Q2YQ8Z6W3V1X5N4M2K0AB"`
	DisplayName string  `json:"displayName" example:"จูน"`
	AvatarURL   *string `json:"avatarUrl"`
	Role        string  `json:"role" enum:"owner,member"`
	// JoinedOn is the day of the latest join in the server timezone (BR-T).
	JoinedOn string `json:"joinedOn" example:"2026-11-02"`
	IsMe     bool   `json:"isMe"`
}
