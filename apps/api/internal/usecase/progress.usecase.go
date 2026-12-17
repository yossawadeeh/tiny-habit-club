package usecase

import (
	"context"
	"time"

	"tiny-habit-club/api/models"
	"tiny-habit-club/api/models/composeModel"
	"tiny-habit-club/api/shared/utils"
)

// MemberProgress is one active member's progress in the club (BR-G, BR-S).
type MemberProgress struct {
	Member       composeModel.Member
	AvatarURL    *string
	IsMe         bool
	Progress     utils.Progress
	TodayCheckIn *models.CheckIn
	// TodayOverGoal: today's check-in came after this period's goal was
	// reached, shown as "เกินเป้า ✨" (US-6.1 AC3).
	TodayOverGoal bool
}

// ClubProgress is the club page's "วันนี้ของ Club" card and "🎯 เป้าของรอบนี้"
// box (US-7.1).
type ClubProgress struct {
	Club  *composeModel.ClubSummary
	Today time.Time
	// PeriodEnd and DaysLeft are for the club's current period, today included
	// ([C #33]). Every member's period ends on the same day.
	PeriodEnd    time.Time
	DaysLeft     int
	ReachedCount int
	// Members: most check-ins still missing first, then by name ([C #33]).
	Members []MemberProgress
	// CheckedIn: in the order they checked in today. NotCheckedIn: by name.
	CheckedIn    []MemberProgress
	NotCheckedIn []MemberProgress
	// Longest is "Streak ยาวที่สุดใน Club" (US-7.2 AC5): the current member
	// with the highest longest streak, on a tie whoever reached it first. Nil
	// when nobody has a streak yet ([C #34]).
	Longest *MemberProgress
}

// HomeClub is one card on Home (US-3.3 AC1).
type HomeClub struct {
	Club           composeModel.ClubSummary
	Mine           utils.Progress
	CheckedInCount int // active members who checked in today
}

// MemberHistory is one member's calendar for one month (US-7.2 AC3–AC4).
type MemberHistory struct {
	Member    composeModel.MemberJoins
	AvatarURL *string
	IsMe      bool
	Today     time.Time
	Month     time.Time // first day of the month shown
	History   utils.History
	// CheckIns in the month by day ("2006-01-02"): the calendar shows the
	// time, and my own yesterday's can be cancelled from it ([C #42]).
	CheckIns map[string]*models.CheckIn
}

// ProgressUsecase is F7 for the club page and Home.
type ProgressUsecase interface {
	// ClubToday: active members only (CLUB_NOT_FOUND otherwise). A fixed
	// number of queries whatever the member count (AC5).
	ClubToday(ctx context.Context, userID uint, clubPublicID string) (*ClubProgress, error)
	// Home returns my clubs, at risk first, then not checked in today, then
	// the rest, each group in the order the clubs were created (US-3.3 AC3).
	Home(ctx context.Context, userID uint) ([]HomeClub, error)
	// MemberHistory: the viewer must be an active member (CLUB_NOT_FOUND) and
	// so must the member shown (MEMBER_NOT_FOUND, AC5 hides who left). month
	// is "YYYY-MM" from the club's start or the member's first join up to this
	// month; "" is this month. A fixed number of queries.
	MemberHistory(ctx context.Context, userID uint, clubPublicID, memberPublicID, month string) (*MemberHistory, error)
}
