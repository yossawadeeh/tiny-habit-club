package usecase_test

import (
	"context"
	"testing"
	"time"

	"tiny-habit-club/api/shared/utils"
)

// clubID resolves a club's internal id from its public id.
func (e *progressEnv) clubID(publicID string) uint {
	e.clubs.mu.Lock()
	defer e.clubs.mu.Unlock()
	for _, c := range e.clubs.clubs {
		if c.PublicID == publicID {
			return c.ID
		}
	}
	return 0
}

// leave marks the user's open membership as left at the given instant.
func (e *progressEnv) leave(clubPublicID string, userID uint, at time.Time) {
	id := e.clubID(clubPublicID)
	e.clubs.mu.Lock()
	defer e.clubs.mu.Unlock()
	for _, m := range e.clubs.members {
		if m.ClubID == id && m.UserID == userID && m.LeftAt == nil {
			m.LeftAt = &at
		}
	}
}

func (e *progressEnv) checkInEvery(club string, userID uint, ds ...string) {
	for _, d := range ds {
		e.checkIn(club, userID, bkkAt(d, "07:00"))
	}
}

// Weeks of the weekly club (3 per week, since Sun 15 Nov); today is Wed 25 Nov.
var (
	week15 = []string{"2026-11-15", "2026-11-16", "2026-11-17"}
	week22 = []string{"2026-11-22", "2026-11-23", "2026-11-24"}
)

func TestClubLongestStreakIsTheHighestCurrentMemberAC5(t *testing.T) {
	e := newProgressEnv(t)
	club := e.weeklyClub(t, 8, 9, 10)
	e.checkInEvery(club, 9, append(week15, week22...)...) // แฟน: 2 weeks
	e.checkInEvery(club, 10, week22...)                   // บีม: 1 week
	p, err := e.uc.ClubToday(context.Background(), 7, club)
	if err != nil {
		t.Fatal(err)
	}
	if p.Longest == nil || p.Longest.Member.DisplayName != "แฟน" || p.Longest.Progress.Streak.Longest != 2 {
		t.Fatalf("longest = %+v, want แฟน · 2", p.Longest)
	}
}

// AC5 [P]: a member who left is not counted, even with the longest streak.
func TestClubLongestStreakIgnoresMembersWhoLeftAC5(t *testing.T) {
	e := newProgressEnv(t)
	club := e.weeklyClub(t, 8, 9)
	e.checkInEvery(club, 8, append(week15, week22...)...) // ต้น: 2 weeks, then leaves
	e.checkInEvery(club, 9, week22...)                    // แฟน: 1 week
	e.leave(club, 8, bkkAt("2026-11-25", "08:00"))
	p, err := e.uc.ClubToday(context.Background(), 7, club)
	if err != nil {
		t.Fatal(err)
	}
	if p.Longest == nil || p.Longest.Member.DisplayName != "แฟน" || p.Longest.Progress.Streak.Longest != 1 {
		t.Fatalf("longest = %+v, want แฟน · 1 (ต้น left)", p.Longest)
	}
}

// AC5 [C #18]: on a tie, whoever reached that length first.
func TestClubLongestStreakTieGoesToWhoReachedItFirstAC5(t *testing.T) {
	e := newProgressEnv(t)
	club := e.weeklyClub(t, 8, 9)
	// Both have a best of 1 week. ต้น reached it on Tue 17 Nov, แฟน only on Tue 24 Nov,
	// although แฟน comes first by name.
	e.checkInEvery(club, 8, week15...)
	e.checkInEvery(club, 9, week22...)
	p, err := e.uc.ClubToday(context.Background(), 7, club)
	if err != nil {
		t.Fatal(err)
	}
	if p.Longest == nil || p.Longest.Member.DisplayName != "ต้น" {
		t.Fatalf("longest = %+v, want ต้น (reached 1 week first)", p.Longest)
	}
}

// [C #34]: nobody has a streak yet → no name to show.
func TestClubLongestStreakIsEmptyWhenNobodyHasOne(t *testing.T) {
	e := newProgressEnv(t)
	club := e.weeklyClub(t, 8)
	e.checkIn(club, 8, bkkAt("2026-11-23", "07:00"))
	p, err := e.uc.ClubToday(context.Background(), 7, club)
	if err != nil {
		t.Fatal(err)
	}
	if p.Longest != nil {
		t.Fatalf("longest = %+v, want none", p.Longest)
	}
}

func TestMemberHistoryOfAFriend(t *testing.T) {
	e := newProgressEnv(t)
	club := e.weeklyClub(t, 8)
	e.checkInEvery(club, 8, week15...)
	e.checkIn(club, 8, bkkAt("2026-11-24", "07:10"))
	h, err := e.uc.MemberHistory(context.Background(), 7, club, "01USERต้น", "2026-11")
	if err != nil {
		t.Fatal(err)
	}
	if h.Member.DisplayName != "ต้น" || h.IsMe || h.Month.Format("2006-01") != "2026-11" || h.Today.Format("2006-01-02") != "2026-11-25" {
		t.Fatalf("history = %+v", h)
	}
	if len(h.History.Days) != 30 || h.History.Days[13].State != utils.DayNotMember || h.History.Days[14].State != utils.DayCheckedIn {
		t.Errorf("14 Nov = %s, 15 Nov = %s, want not_member then checked_in", h.History.Days[13].State, h.History.Days[14].State)
	}
	if c := h.CheckIns["2026-11-24"]; c == nil || c.CreatedAt.In(bkk).Format("15:04") != "07:10" {
		t.Errorf("24 Nov check-in = %+v", c)
	}
	if len(h.CheckIns) != 4 {
		t.Errorf("check-ins in the month = %d, want 4", len(h.CheckIns))
	}
	if h.History.Streak.Current != 1 || h.History.Streak.Longest != 1 || h.History.Streak.GoalType != "weekly" {
		t.Errorf("streak = %+v, want 1 / 1 week", h.History.Streak)
	}
	if got := h.History.FirstMonth.Format("2006-01"); got != "2026-11" {
		t.Errorf("first month = %s", got)
	}
}

func TestMemberHistoryDefaultsToThisMonthAndMarksMe(t *testing.T) {
	e := newProgressEnv(t)
	club := e.weeklyClub(t, 8)
	h, err := e.uc.MemberHistory(context.Background(), 7, club, "01USERมายด์", "")
	if err != nil {
		t.Fatal(err)
	}
	if !h.IsMe || h.Month.Format("2006-01") != "2026-11" || h.History.Days[24].State != utils.DayToday {
		t.Fatalf("isMe=%v month=%s 25 Nov=%s", h.IsMe, h.Month.Format("2006-01"), h.History.Days[24].State)
	}
}

// E13 / US-5.4 AC2 through the usecase: both joins are read, the streak only
// counts since the latest one.
func TestMemberHistoryAfterRejoinKeepsOldDaysE13(t *testing.T) {
	e := newProgressEnv(t)
	club := e.weeklyClub(t, 8)
	e.checkInEvery(club, 8, week15...)
	e.leave(club, 8, bkkAt("2026-11-18", "12:00"))
	e.clubs.addMemberAt(e.clubID(club), 8, bkkAt("2026-11-24", "09:00"))
	e.checkIn(club, 8, bkkAt("2026-11-24", "09:30"))

	h, err := e.uc.MemberHistory(context.Background(), 7, club, "01USERต้น", "2026-11")
	if err != nil {
		t.Fatal(err)
	}
	day := func(n int) utils.DayState { return h.History.Days[n-1].State }
	if day(15) != utils.DayCheckedIn || day(18) != utils.DayMissed || day(20) != utils.DayNotMember || day(24) != utils.DayCheckedIn {
		t.Errorf("15/18/20/24 Nov = %s %s %s %s", day(15), day(18), day(20), day(24))
	}
	// Week 15–21 was cut short by leaving and is left out; 22–28 is partial from Tue 24.
	if n := len(h.History.Periods); n != 1 || !h.History.Periods[0].Partial {
		t.Fatalf("periods = %+v, want only the partial week after rejoining", h.History.Periods)
	}
	// The met week before leaving no longer counts: 1/3 this week, nothing yet.
	if h.History.Streak.Current != 0 || h.History.Streak.Longest != 0 {
		t.Errorf("streak = %+v, want 0 / 0 since the rejoin", h.History.Streak)
	}
}

func TestMemberHistoryOnlyForMembers(t *testing.T) {
	e := newProgressEnv(t)
	club := e.weeklyClub(t, 8, 9)
	_, err := e.uc.MemberHistory(context.Background(), 10, club, "01USERต้น", "")
	wantCode(t, err, "CLUB_NOT_FOUND")

	// The friend must be a current member of this club.
	_, err = e.uc.MemberHistory(context.Background(), 7, club, "01USERบีม", "")
	wantCode(t, err, "MEMBER_NOT_FOUND")
	_, err = e.uc.MemberHistory(context.Background(), 7, club, "nobody", "")
	wantCode(t, err, "MEMBER_NOT_FOUND")
	e.leave(club, 9, bkkAt("2026-11-25", "08:00"))
	_, err = e.uc.MemberHistory(context.Background(), 7, club, "01USERแฟน", "")
	wantCode(t, err, "MEMBER_NOT_FOUND")
}

func TestMemberHistoryRejectsMonthsOutOfRange(t *testing.T) {
	e := newProgressEnv(t)
	club := e.weeklyClub(t, 8)
	for _, m := range []string{"2026-13", "11-2026", "2026-1", "abc", "2026-10", "2026-12"} {
		_, err := e.uc.MemberHistory(context.Background(), 7, club, "01USERต้น", m)
		wantCode(t, err, "HISTORY_MONTH_INVALID")
	}
}
