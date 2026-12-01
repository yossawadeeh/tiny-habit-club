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
}

// ClubListResponse is GET /api/clubs.
type ClubListResponse struct {
	Clubs    []ClubResponse `json:"clubs"`
	MaxClubs int            `json:"maxClubs" example:"20"`
}
