package utils

import (
	"reflect"
	"testing"
)

func overGoalDays(p Period) []string {
	out := []string{}
	for _, day := range p.OverGoal {
		out = append(out, ymd(day))
	}
	return out
}

// US-6.1 AC3: the check-ins after the period's goal is reached are "เกินเป้า".
func TestOverGoalAreTheCheckInsPastTheTarget(t *testing.T) {
	// week of Sun 22 Nov, target 3: Sun, Mon, Tue reach it; Wed and Fri are extra
	p := compute([]GoalChange{weekly(3, "2026-11-01")}, "2026-11-01", "2026-11-28",
		days("2026-11-22", "2026-11-23", "2026-11-24", "2026-11-25", "2026-11-27"))
	if got := overGoalDays(periodStarting(t, p, "2026-11-22")); !reflect.DeepEqual(got, []string{"2026-11-25", "2026-11-27"}) {
		t.Fatalf("over goal = %v, want 25 and 27 Nov", got)
	}
}

func TestExactlyTheTargetIsNotOverGoal(t *testing.T) {
	p := compute([]GoalChange{weekly(3, "2026-11-01")}, "2026-11-01", "2026-11-28",
		days("2026-11-22", "2026-11-23", "2026-11-24"))
	if got := overGoalDays(periodStarting(t, p, "2026-11-22")); len(got) != 0 {
		t.Fatalf("over goal = %v, want none", got)
	}
}

// A new period starts counting again: its first check-ins are not extra.
func TestOverGoalStartsAgainEachPeriod(t *testing.T) {
	p := compute([]GoalChange{weekly(2, "2026-11-01")}, "2026-11-01", "2026-12-01",
		days("2026-11-26", "2026-11-27", "2026-11-28", "2026-11-29", "2026-11-30", "2026-12-01"))
	if got := overGoalDays(periodStarting(t, p, "2026-11-22")); !reflect.DeepEqual(got, []string{"2026-11-28"}) {
		t.Fatalf("week of 22 Nov over goal = %v, want 28 Nov", got)
	}
	if got := overGoalDays(periodStarting(t, p, "2026-11-29")); !reflect.DeepEqual(got, []string{"2026-12-01"}) {
		t.Fatalf("week of 29 Nov over goal = %v, want only 1 Dec", got)
	}
}

// Monthly goal; a prorated first period counts against its own (smaller) target.
func TestOverGoalUsesThePeriodsOwnTarget(t *testing.T) {
	// joined 25 Nov, 8/month → prorated 2 for the rest of November (BR-G5)
	p := compute([]GoalChange{monthly(8, "2026-11-01")}, "2026-11-25", "2026-11-30",
		days("2026-11-25", "2026-11-26", "2026-11-27"))
	cur := mustCurrent(t, p)
	if cur.Target != 2 || !reflect.DeepEqual(overGoalDays(cur), []string{"2026-11-27"}) {
		t.Fatalf("target %d over goal %v, want 2 and 27 Nov", cur.Target, overGoalDays(cur))
	}
}

// A daily goal can't be exceeded (one check-in a day).
func TestDailyGoalIsNeverOverGoal(t *testing.T) {
	p := compute([]GoalChange{daily("2026-11-01")}, "2026-11-01", "2026-11-25",
		days("2026-11-23", "2026-11-24", "2026-11-25"))
	for _, per := range p.Periods {
		if len(per.OverGoal) != 0 {
			t.Fatalf("daily period %s over goal %v", ymd(per.Start), overGoalDays(per))
		}
	}
}

// Over goal does not change the streak (BR-S): reaching the goal is what counts.
func TestOverGoalDoesNotChangeTheStreak(t *testing.T) {
	base := days("2026-11-15", "2026-11-16", "2026-11-22", "2026-11-23")
	extra := append(days("2026-11-17", "2026-11-24"), base...)
	a := compute([]GoalChange{weekly(2, "2026-11-01")}, "2026-11-15", "2026-11-25", base)
	b := compute([]GoalChange{weekly(2, "2026-11-01")}, "2026-11-15", "2026-11-25", extra)
	if a.Streak.Current != b.Streak.Current || a.Streak.Longest != b.Streak.Longest ||
		ymd(*a.Streak.LongestReachedOn) != ymd(*b.Streak.LongestReachedOn) {
		t.Fatalf("streak %+v vs %+v with extra check-ins", a.Streak, b.Streak)
	}
}

// The calendar marks the extra days (shown in the day's popup).
func TestHistoryMarksOverGoalDays(t *testing.T) {
	h := MonthHistory(HistoryInput{
		Goals:       []GoalChange{weekly(1, "2026-11-01")},
		Memberships: []Membership{{JoinedAt: d("2026-11-01")}},
		CheckIns:    []HistoryCheckIn{{Day: d("2026-11-23")}, {Day: d("2026-11-24")}},
		Month:       d("2026-11-01"), Today: d("2026-11-25"), Location: bkk,
	})
	for _, day := range h.Days {
		want := ymd(day.Date) == "2026-11-24"
		if day.OverGoal != want {
			t.Fatalf("%s over goal = %v, want %v", ymd(day.Date), day.OverGoal, want)
		}
	}
}

// Backdating: "over" follows the calendar order of the days, not the order they
// were pressed, so filling an earlier day moves the badge to a later one.
func TestOverGoalFollowsCalendarOrderWhenBackdating(t *testing.T) {
	goals := []GoalChange{weekly(3, "2026-11-01")}
	before := compute(goals, "2026-11-01", "2026-11-28", days("2026-11-23", "2026-11-24", "2026-11-26"))
	if got := overGoalDays(periodStarting(t, before, "2026-11-22")); len(got) != 0 {
		t.Fatalf("Mon, Tue, Thu over goal = %v, want none", got)
	}
	after := compute(goals, "2026-11-01", "2026-11-28", days("2026-11-23", "2026-11-24", "2026-11-25", "2026-11-26"))
	if got := overGoalDays(periodStarting(t, after, "2026-11-22")); !reflect.DeepEqual(got, []string{"2026-11-26"}) {
		t.Fatalf("after backdating Wed over goal = %v, want Thu 26 Nov", got)
	}
}

// A goal change mid-month: each split period uses its own target.
func TestOverGoalUsesTheTargetOfEachSplitPeriodAfterAChange(t *testing.T) {
	// weekly 3 until 28 Nov, then monthly 8 → 29–30 Nov is a partial period of 1
	goals := []GoalChange{weekly(3, "2026-11-01"), monthly(8, "2026-11-29")}
	checks := []HistoryCheckIn{}
	for _, s := range []string{"2026-11-22", "2026-11-23", "2026-11-24", "2026-11-25", "2026-11-29", "2026-11-30"} {
		checks = append(checks, HistoryCheckIn{Day: d(s)})
	}
	h := MonthHistory(HistoryInput{
		Goals: goals, Memberships: []Membership{{JoinedAt: d("2026-11-01")}}, CheckIns: checks,
		Month: d("2026-11-01"), Today: d("2026-12-02"), Location: bkk,
	})
	for _, day := range h.Days {
		want := ymd(day.Date) == "2026-11-25" || ymd(day.Date) == "2026-11-30"
		if want != day.OverGoal {
			t.Fatalf("%s over goal = %v, want %v", ymd(day.Date), day.OverGoal, want)
		}
	}
}

// Same-type change (3 → 2 per week): the week after the change uses the new target.
func TestOverGoalUsesTheNewTargetAfterASameTypeChange(t *testing.T) {
	goals := []GoalChange{weekly(3, "2026-11-01"), weekly(2, "2026-11-22")}
	p := compute(goals, "2026-11-01", "2026-11-28", days("2026-11-23", "2026-11-24", "2026-11-25"))
	if got := overGoalDays(periodStarting(t, p, "2026-11-22")); !reflect.DeepEqual(got, []string{"2026-11-25"}) {
		t.Fatalf("over goal = %v, want 25 Nov (target 2)", got)
	}
}

// Left and rejoined: each membership counts on its own and the days of the
// earlier one never count toward the new period.
func TestOverGoalAfterLeavingAndRejoining(t *testing.T) {
	ms := []Membership{joined("2026-11-19"), joinedLeft("2026-10-18", "2026-11-10")}
	checks := []HistoryCheckIn{}
	for _, s := range []string{"2026-11-02", "2026-11-03", "2026-11-04", "2026-11-05", "2026-11-09", "2026-11-19", "2026-11-20", "2026-11-21"} {
		checks = append(checks, HistoryCheckIn{Day: d(s)})
	}
	h := MonthHistory(HistoryInput{
		Goals: []GoalChange{weekly(3, "2026-10-18")}, Memberships: ms, CheckIns: checks,
		Month: d("2026-11-01"), Today: d("2026-11-25"), Location: bkk,
	})
	for _, day := range h.Days {
		want := ymd(day.Date) == "2026-11-05" || ymd(day.Date) == "2026-11-21" // 4th of 3, and 3rd of 2 after rejoin
		if want != day.OverGoal {
			t.Fatalf("%s over goal = %v, want %v", ymd(day.Date), day.OverGoal, want)
		}
	}
}
