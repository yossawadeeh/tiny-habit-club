package utils

import (
	"testing"
	"time"
)

func joined(from string) Membership { return Membership{JoinedAt: d(from)} }

func joinedLeft(from, left string) Membership {
	l := d(left).Add(12 * time.Hour)
	return Membership{JoinedAt: d(from), LeftAt: &l}
}

func checkedOn(ss ...string) []HistoryCheckIn {
	out := make([]HistoryCheckIn, len(ss))
	for i, s := range ss {
		out[i] = HistoryCheckIn{Day: d(s)}
	}
	return out
}

func history(goals []GoalChange, ms []Membership, checkIns []HistoryCheckIn, month, today string) History {
	return MonthHistory(HistoryInput{
		Goals:       goals,
		Memberships: ms,
		CheckIns:    checkIns,
		Month:       d(month),
		Today:       d(today),
		Location:    bkk,
	})
}

func stateOn(t *testing.T, h History, day string) DayState {
	t.Helper()
	for _, x := range h.Days {
		if ymd(x.Date) == day {
			return x.State
		}
	}
	t.Fatalf("no day %s in the month", day)
	return ""
}

func periodStarts(h History) []string {
	out := make([]string, len(h.Periods))
	for i, p := range h.Periods {
		out[i] = ymd(p.Start)
	}
	return out
}

func sameList(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// E16: a 3-per-week club created on Wednesday 25 Nov. Sunday–Tuesday of that
// week (and every earlier day) are "not a member yet"; the first week needs
// 3 × 4/7 rounded up = 2.
func TestHistoryDaysBeforeTheClubAreNotMemberE16(t *testing.T) {
	ci := checkedOn("2026-11-25")
	ci = append(ci, HistoryCheckIn{Day: d("2026-11-26"), Backdated: true})
	h := history([]GoalChange{weekly(3, "2026-11-25")}, []Membership{joined("2026-11-25")}, ci, "2026-11-01", "2026-11-27")

	if len(h.Days) != 30 || ymd(h.Days[0].Date) != "2026-11-01" || ymd(h.Days[29].Date) != "2026-11-30" {
		t.Fatalf("days = %d from %s, want all 30 days of November", len(h.Days), ymd(h.Days[0].Date))
	}
	want := map[string]DayState{
		"2026-11-01": DayNotMember, "2026-11-22": DayNotMember, "2026-11-24": DayNotMember,
		"2026-11-25": DayCheckedIn, "2026-11-26": DayBackdated, "2026-11-27": DayToday,
		"2026-11-28": DayFuture, "2026-11-30": DayFuture,
	}
	for day, s := range want {
		if got := stateOn(t, h, day); got != s {
			t.Errorf("%s = %q, want %q", day, got, s)
		}
	}
	if len(h.Periods) != 1 {
		t.Fatalf("periods = %v, want only the first (partial) week", periodStarts(h))
	}
	if p := h.Periods[0]; ymd(p.Start) != "2026-11-25" || p.Target != 2 || p.Count != 2 || !p.Reached || p.Status != PeriodActive {
		t.Errorf("first week = %+v, want 25–28 Nov, 2/2 reached, active", p)
	}
	if ymd(h.FirstMonth) != "2026-11-01" {
		t.Errorf("first month = %s, want 2026-11-01", ymd(h.FirstMonth))
	}
}

func TestHistoryMissedDayAndTodayWithCheckIn(t *testing.T) {
	h := history([]GoalChange{daily("2026-11-20")}, []Membership{joined("2026-11-20")},
		checkedOn("2026-11-20", "2026-11-22", "2026-11-23"), "2026-11-01", "2026-11-23")
	want := map[string]DayState{
		"2026-11-19": DayNotMember, "2026-11-20": DayCheckedIn, "2026-11-21": DayMissed,
		"2026-11-22": DayCheckedIn, "2026-11-23": DayToday, "2026-11-24": DayFuture,
	}
	for day, s := range want {
		if got := stateOn(t, h, day); got != s {
			t.Errorf("%s = %q, want %q", day, got, s)
		}
	}
	if h.Streak.Current != 2 || h.Streak.Longest != 2 || h.Streak.GoalType != "daily" {
		t.Errorf("streak = %+v, want 2 / longest 2 days", h.Streak)
	}
}

// AC3.1: a month where the target changed from 3 to 2 a week: the week before
// the change is judged with 3, the week after with 2.
func TestHistoryOldPeriodsKeepTheirOwnGoalAC3_1(t *testing.T) {
	goals := []GoalChange{weekly(3, "2026-11-01"), weekly(2, "2026-11-15")}
	h := history(goals, []Membership{joined("2026-11-01")},
		checkedOn("2026-11-02", "2026-11-03", "2026-11-09", "2026-11-10", "2026-11-16", "2026-11-17"),
		"2026-11-01", "2026-11-25")
	if got := periodStarts(h); !sameList(got, []string{"2026-11-01", "2026-11-08", "2026-11-15", "2026-11-22"}) {
		t.Fatalf("periods = %v", got)
	}
	week2, week3 := h.Periods[1], h.Periods[2]
	if week2.Target != 3 || week2.Reached || week2.Status != PeriodMissed {
		t.Errorf("8–14 Nov = %d/%d %s, want 2/3 missed (old goal)", week2.Count, week2.Target, week2.Status)
	}
	if week3.Target != 2 || !week3.Reached || week3.Status != PeriodMet {
		t.Errorf("15–21 Nov = %d/%d %s, want 2/2 met (new goal)", week3.Count, week3.Target, week3.Status)
	}
	if h.Streak.Current != 1 || h.Streak.GoalType != "weekly" {
		t.Errorf("streak = %+v, want 1 week", h.Streak)
	}
}

// E16.2 in a month: weekly 3 until Saturday 28 Nov, then 29–30 Nov is a
// partial monthly period (8 × 2/30 → 1), and the streak unit becomes เดือน.
func TestHistoryGoalTypeChangedMidMonth(t *testing.T) {
	goals := []GoalChange{weekly(3, "2026-11-01"), monthly(8, "2026-11-29")}
	checks := checkedOn("2026-11-02", "2026-11-03", "2026-11-04", "2026-11-30")
	h := history(goals, []Membership{joined("2026-11-01")}, checks, "2026-11-01", "2026-12-02")
	if got := periodStarts(h); !sameList(got, []string{"2026-11-01", "2026-11-08", "2026-11-15", "2026-11-22", "2026-11-29"}) {
		t.Fatalf("periods = %v", got)
	}
	first, last := h.Periods[0], h.Periods[4]
	if first.GoalType != "weekly" || !first.Reached || first.Status != PeriodMet {
		t.Errorf("1–7 Nov = %+v, want weekly met", first)
	}
	if last.GoalType != "monthly" || !last.Partial || last.Target != 1 || !last.Reached || ymd(last.End) != "2026-11-30" {
		t.Errorf("29–30 Nov = %+v, want partial monthly 1/1", last)
	}
	if h.Streak.GoalType != "monthly" || h.Streak.Current != 1 {
		t.Errorf("streak = %+v, want 1 month (BR-S6)", h.Streak)
	}
}

// February has 28 days and a monthly goal keeps its target (E16.3).
func TestHistoryFebruary(t *testing.T) {
	h := history([]GoalChange{monthly(4, "2027-01-01")}, []Membership{joined("2027-01-01")},
		checkedOn("2027-02-01", "2027-02-10", "2027-02-20", "2027-02-28"), "2027-02-14", "2027-03-05")
	if len(h.Days) != 28 || ymd(h.Days[27].Date) != "2027-02-28" {
		t.Fatalf("days = %d, want 28", len(h.Days))
	}
	if h.Days[0].Date.Weekday() != time.Monday {
		t.Errorf("1 Feb 2027 is a %s, want Monday", h.Days[0].Date.Weekday())
	}
	if len(h.Periods) != 1 {
		t.Fatalf("periods = %v, want February only", periodStarts(h))
	}
	if p := h.Periods[0]; p.Target != 4 || p.Count != 4 || p.Status != PeriodMet || p.Partial {
		t.Errorf("February = %+v, want 4/4 met, full", p)
	}
	if stateOn(t, h, "2027-02-02") != DayMissed {
		t.Errorf("2 Feb should be missed")
	}
}

// E13 / US-5.4 AC2: history before leaving stays, the gap is "not a member",
// and the streak counts only from the latest join.
func TestHistoryRejoinKeepsHistoryButRestartsStreakE13(t *testing.T) {
	ms := []Membership{joined("2026-11-19"), joinedLeft("2026-10-18", "2026-11-10")}
	h := history([]GoalChange{weekly(3, "2026-10-18")}, ms, append(append([]HistoryCheckIn{},
		checkedOn("2026-11-02", "2026-11-03", "2026-11-04", "2026-11-09")...),
		checkedOn("2026-11-19", "2026-11-20")...), "2026-11-01", "2026-11-25")

	want := map[string]DayState{
		"2026-11-02": DayCheckedIn, "2026-11-05": DayMissed, "2026-11-10": DayMissed,
		"2026-11-11": DayNotMember, "2026-11-18": DayNotMember, "2026-11-19": DayCheckedIn,
		"2026-11-21": DayMissed,
	}
	for day, s := range want {
		if got := stateOn(t, h, day); got != s {
			t.Errorf("%s = %q, want %q", day, got, s)
		}
	}
	// The week cut short by leaving is left out; the first week back is partial.
	if got := periodStarts(h); !sameList(got, []string{"2026-11-01", "2026-11-19", "2026-11-22"}) {
		t.Fatalf("periods = %v, want 1 Nov (before leaving), 19 Nov (partial), 22 Nov", got)
	}
	if p := h.Periods[0]; !p.Reached || p.Status != PeriodMet {
		t.Errorf("1–7 Nov = %+v, want met", p)
	}
	if p := h.Periods[1]; p.Target != 2 || !p.Reached {
		t.Errorf("19–21 Nov = %+v, want 2/2 (BR-G5)", p)
	}
	if h.Streak.Current != 1 || h.Streak.Longest != 1 {
		t.Errorf("streak = %+v, want 1 / longest 1 since the rejoin", h.Streak)
	}
	if ymd(h.FirstMonth) != "2026-10-01" {
		t.Errorf("first month = %s, want 2026-10-01 (first join)", ymd(h.FirstMonth))
	}
}

func TestHistoryMonthBeforeTheClubIsAllNotMember(t *testing.T) {
	h := history([]GoalChange{weekly(3, "2026-11-25")}, []Membership{joined("2026-11-25")}, nil, "2026-10-01", "2026-11-27")
	for _, x := range h.Days {
		if x.State != DayNotMember {
			t.Fatalf("%s = %q, want not_member", ymd(x.Date), x.State)
		}
	}
	if len(h.Periods) != 0 {
		t.Errorf("periods = %v, want none", periodStarts(h))
	}
}

// A period of an earlier membership can no longer be backdated (the member
// left), so it is judged at once instead of staying "closing": left on
// Saturday 21 Nov, rejoined Sunday 22 Nov, today is that Sunday.
func TestHistoryEarlierMembershipHasNoClosingPeriod(t *testing.T) {
	goals := []GoalChange{weekly(3, "2026-11-01")}
	ms := []Membership{joinedLeft("2026-11-01", "2026-11-21"), joined("2026-11-22")}
	missed := history(goals, ms, checkedOn("2026-11-16", "2026-11-17"), "2026-11-01", "2026-11-22")
	met := history(goals, ms, checkedOn("2026-11-16", "2026-11-17", "2026-11-18"), "2026-11-01", "2026-11-22")
	for _, c := range []struct {
		h    History
		want PeriodStatus
	}{{missed, PeriodMissed}, {met, PeriodMet}} {
		var week *Period
		for i := range c.h.Periods {
			if ymd(c.h.Periods[i].Start) == "2026-11-15" {
				week = &c.h.Periods[i]
			}
		}
		if week == nil || week.Status != c.want {
			t.Errorf("15–21 Nov = %+v, want %s", week, c.want)
		}
	}
}
