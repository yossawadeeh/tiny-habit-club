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
}

// HomeClub is one card on Home (US-3.3 AC1).
type HomeClub struct {
	Club           composeModel.ClubSummary
	Mine           utils.Progress
	CheckedInCount int // active members who checked in today
}

// ProgressUsecase is F7 for the club page and Home.
type ProgressUsecase interface {
	// ClubToday: active members only (CLUB_NOT_FOUND otherwise). A fixed
	// number of queries whatever the member count (AC5).
	ClubToday(ctx context.Context, userID uint, clubPublicID string) (*ClubProgress, error)
	// Home returns my clubs, at risk first, then not checked in today, then
	// the rest, each group in the order the clubs were created (US-3.3 AC3).
	Home(ctx context.Context, userID uint) ([]HomeClub, error)
}
