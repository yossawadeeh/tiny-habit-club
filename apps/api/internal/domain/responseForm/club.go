package responseForm

// GoalResponse is a club goal. Dates are calendar days in the server timezone.
type GoalResponse struct {
	Type          string `json:"type" enums:"daily,weekly,monthly" example:"weekly"`
	Target        int    `json:"target" example:"3"`
	EffectiveFrom string `json:"effectiveFrom" example:"2026-11-25"`
}

// ClubResponse is a club as one member sees it.
type ClubResponse struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Description *string       `json:"description"`
	Emoji       string        `json:"emoji"`
	Role        string        `json:"role" enums:"owner,member"`
	MemberCount int           `json:"memberCount"`
	MaxMembers  int           `json:"maxMembers" example:"30"`
	StartDate   string        `json:"startDate" example:"2026-11-25"`
	Goal        GoalResponse  `json:"goal"`
	PendingGoal *GoalResponse `json:"pendingGoal"`
	// InviteToken is only sent to members; every member may copy the link (US-4.1 AC2).
	InviteToken string `json:"inviteToken"`
}

// InvitePreviewResponse is what an invite link shows before joining (US-4.3 AC1):
// no chat, no member data.
type InvitePreviewResponse struct {
	Name        string       `json:"name"`
	Emoji       string       `json:"emoji"`
	Goal        GoalResponse `json:"goal"`
	MemberCount int          `json:"memberCount"`
	MaxMembers  int          `json:"maxMembers"`
	IsFull      bool         `json:"isFull"`
	// IsMember is true when the signed-in viewer is already in the club; then ClubID is set.
	IsMember bool    `json:"isMember"`
	ClubID   *string `json:"clubId"`
}

// ClubListResponse is GET /api/clubs.
type ClubListResponse struct {
	Clubs    []ClubResponse `json:"clubs"`
	MaxClubs int            `json:"maxClubs" example:"20"`
}
