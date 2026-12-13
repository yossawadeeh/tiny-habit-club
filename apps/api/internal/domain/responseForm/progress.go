package responseForm

// StreakResponse: consecutive periods reached (BR-S). The unit follows goalType
// (daily = วัน, weekly = สัปดาห์, monthly = เดือน, US-7.2 AC1).
type StreakResponse struct {
	Current  int    `json:"current" example:"5"`
	GoalType string `json:"goalType" enums:"daily,weekly,monthly" example:"weekly"`
}

// PeriodProgressResponse is one member's progress in the current period.
type PeriodProgressResponse struct {
	GoalType string `json:"goalType" enums:"daily,weekly,monthly" example:"weekly"`
	Count    int    `json:"count" example:"1"`
	// Target is prorated in a partial period (BR-G5).
	Target   int  `json:"target" example:"3"`
	Missing  int  `json:"missing" example:"2"`
	DaysLeft int  `json:"daysLeft" example:"4"`
	Reached  bool `json:"reached"`
	// Badge (BR-G4): reached 🎉, at_risk ⚠️, failed ❌, not_started 👀, "" none.
	Badge          string         `json:"badge" enums:"reached,at_risk,failed,not_started," example:"at_risk"`
	CheckedInToday bool           `json:"checkedInToday"`
	Streak         StreakResponse `json:"streak"`
}

// MemberResponse is a club member's public profile.
type MemberResponse struct {
	ID          string  `json:"id"`
	DisplayName string  `json:"displayName"`
	AvatarURL   *string `json:"avatarUrl"`
	IsMe        bool    `json:"isMe"`
}

// CheckedInMemberResponse is a member who checked in today, with that check-in.
type CheckedInMemberResponse struct {
	Member  MemberResponse  `json:"member"`
	CheckIn CheckInResponse `json:"checkIn"`
}

// MemberProgressResponse is one row of the "🎯 เป้าของรอบนี้" box.
type MemberProgressResponse struct {
	Member   MemberResponse         `json:"member"`
	Progress PeriodProgressResponse `json:"progress"`
}

// ClubProgressResponse is the club page's today card and goal box (US-7.1).
type ClubProgressResponse struct {
	Today string       `json:"today" example:"2026-11-25"`
	Goal  GoalResponse `json:"goal"`
	// PeriodEnd is the last day of the current period; DaysLeft counts today ([C #33]).
	PeriodEnd    string `json:"periodEnd" example:"2026-11-28"`
	DaysLeft     int    `json:"daysLeft" example:"4"`
	MemberCount  int    `json:"memberCount" example:"5"`
	ReachedCount int    `json:"reachedCount" example:"1"`
	// CheckedIn in check-in order; NotCheckedIn by name.
	CheckedIn    []CheckedInMemberResponse `json:"checkedIn"`
	NotCheckedIn []MemberResponse          `json:"notCheckedIn"`
	// Members: most check-ins still missing first, then by name ([C #33]).
	Members []MemberProgressResponse `json:"members"`
}
