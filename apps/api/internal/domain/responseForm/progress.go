package responseForm

// StreakResponse: consecutive periods reached (BR-S). The unit follows goalType
// (daily = วัน, weekly = สัปดาห์, monthly = เดือน, US-7.2 AC1).
type StreakResponse struct {
	Current int `json:"current" example:"5"`
	// Longest since the latest join, same unit (US-7.2 AC2).
	Longest  int    `json:"longest" example:"7"`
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
	// OverGoal: the check-in came after this period's goal was reached ("เกินเป้า ✨", US-6.1 AC3).
	OverGoal bool `json:"overGoal" example:"false"`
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
	// LongestStreak is "Streak ยาวที่สุดใน Club" (US-7.2 AC5); null when no
	// current member has a streak yet ([C #34]).
	LongestStreak *ClubLongestStreakResponse `json:"longestStreak"`
}

// ClubLongestStreakResponse: the current member with the longest streak; on
// a tie whoever reached it first (US-7.2 AC5).
type ClubLongestStreakResponse struct {
	Member   MemberResponse `json:"member"`
	Longest  int            `json:"longest" example:"9"`
	GoalType string         `json:"goalType" enums:"daily,weekly,monthly" example:"weekly"`
}

// HistoryDayResponse is one day of the history calendar (US-7.2 AC3).
type HistoryDayResponse struct {
	Date string `json:"date" example:"2026-11-24"`
	// State: checked_in ✅, backdated ↩, today ⏳, not_member ➖ (before the
	// club, before joining or between leaving and rejoining, E13/E16),
	// missed (a member, no check-in), future.
	State   string           `json:"state" enums:"checked_in,backdated,today,not_member,missed,future" example:"checked_in"`
	CheckIn *CheckInResponse `json:"checkIn"`
	// OverGoal: the day's check-in came after its period's goal was reached ("เกินเป้า ✨", US-6.1 AC3).
	OverGoal bool `json:"overGoal" example:"false"`
}

// HistoryPeriodResponse is one goal period overlapping the month, judged by
// its own goal (US-7.2 AC3.1).
type HistoryPeriodResponse struct {
	GoalType string `json:"goalType" enums:"daily,weekly,monthly" example:"weekly"`
	Start    string `json:"start" example:"2026-11-22"`
	End      string `json:"end" example:"2026-11-28"`
	Count    int    `json:"count" example:"1"`
	// Target is prorated in a partial period (BR-G5).
	Target  int  `json:"target" example:"3"`
	Partial bool `json:"partial"`
	Reached bool `json:"reached"`
	// Status (BR-G3): active (in progress), closing (over, the last day can
	// still be backdated today), met, missed.
	Status string `json:"status" enums:"active,closing,met,missed" example:"active"`
}

// MemberHistoryResponse is a member's calendar for one month (US-7.2 AC3–AC4).
type MemberHistoryResponse struct {
	Member MemberResponse `json:"member"`
	Today  string         `json:"today" example:"2026-11-25"`
	Month  string         `json:"month" example:"2026-11"`
	// FirstMonth..LastMonth is the range the calendar can move in: from the
	// club's start or the member's first join, to this month.
	FirstMonth string                  `json:"firstMonth" example:"2026-10"`
	LastMonth  string                  `json:"lastMonth" example:"2026-11"`
	Days       []HistoryDayResponse    `json:"days"`
	Periods    []HistoryPeriodResponse `json:"periods"`
	// Streak is since the latest join (BR-S4, E13).
	Streak StreakResponse `json:"streak"`
}
