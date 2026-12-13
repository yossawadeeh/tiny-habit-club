package utils

import (
	"testing"
	"time"
)

// Calendar used below (Asia/Bangkok, weeks are Sunday–Saturday per [C #24]):
//   2026-10-18, 10-25, 11-01, 11-08, 11-15, 11-22, 11-29, 12-06 are Sundays.
//   2026-11-25 is a Wednesday (the PRD's example day).
//   2027-02 has 28 days.

func weekly(target int, from string) GoalChange {
	return GoalChange{GoalType: "weekly", Target: target, EffectiveFrom: d(from)}
}

func monthly(target int, from string) GoalChange {
	return GoalChange{GoalType: "monthly", Target: target, EffectiveFrom: d(from)}
}

func daily(from string) GoalChange {
	return GoalChange{GoalType: "daily", Target: 1, EffectiveFrom: d(from)}
}

func days(ss ...string) []time.Time {
	out := make([]time.Time, len(ss))
	for i, s := range ss {
		out[i] = d(s)
	}
	return out
}

func compute(goals []GoalChange, since, today string, checkIns []time.Time) Progress {
	return ComputeProgress(ProgressInput{
		Goals:       goals,
		MemberSince: d(since),
		CheckIns:    checkIns,
		Today:       d(today),
		Location:    bkk,
	})
}

func ymd(t time.Time) string { return t.Format("2006-01-02") }

func periodStarting(t *testing.T, p Progress, start string) Period {
	t.Helper()
	for _, per := range p.Periods {
		if ymd(per.Start) == start {
			return per
		}
	}
	t.Fatalf("no period starting %s", start)
	return Period{}
}

func mustCurrent(t *testing.T, p Progress) Period {
	t.Helper()
	if p.Current == nil {
		t.Fatal("Current period is nil")
	}
	return *p.Current
}

// Three check-ins in each full week from 2026-10-18 up to the week of 11-15.
var fiveMetWeeks = days(
	"2026-10-19", "2026-10-20", "2026-10-21",
	"2026-10-26", "2026-10-27", "2026-10-28",
	"2026-11-02", "2026-11-03", "2026-11-04",
	"2026-11-09", "2026-11-10", "2026-11-11",
	"2026-11-16", "2026-11-17", "2026-11-18",
)

func TestProgressBadgeBRG4(t *testing.T) {
	goals := []GoalChange{weekly(3, "2026-11-01")}
	cases := []struct {
		name     string
		today    string
		checkIns []time.Time
		want     Badge
		daysLeft int
	}{
		// BR-G4 example, shifted to Friday because the week ends on Saturday:
		// 1/3 done, 2 days left (Fri + Sat), 2 missing → at risk.
		{"two days left, two missing", "2026-11-27", days("2026-11-23"), BadgeAtRisk, 2},
		// Today already checked in: today no longer counts as a day left.
		{"checked in today, one day left, one missing", "2026-11-27", days("2026-11-23", "2026-11-27"), BadgeAtRisk, 2},
		{"fewer days left than missing", "2026-11-28", days("2026-11-23"), BadgeFailed, 1},
		{"nothing yet but enough time", "2026-11-23", nil, BadgeNotStarted, 6},
		{"started and on track", "2026-11-24", days("2026-11-23"), BadgeNone, 5},
		{"reached", "2026-11-26", days("2026-11-23", "2026-11-24", "2026-11-25"), BadgeReached, 3},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := compute(goals, "2026-11-01", c.today, c.checkIns)
			if p.Badge != c.want {
				t.Errorf("Badge = %q, want %q", p.Badge, c.want)
			}
			if p.DaysLeft != c.daysLeft {
				t.Errorf("DaysLeft = %d, want %d", p.DaysLeft, c.daysLeft)
			}
		})
	}
}

func TestProgressDailyGoalNotCheckedInIsAtRisk(t *testing.T) {
	p := compute([]GoalChange{daily("2026-11-20")}, "2026-11-20", "2026-11-25", nil)
	if p.Badge != BadgeAtRisk {
		t.Errorf("Badge = %q, want %q (1 day left, 1 missing)", p.Badge, BadgeAtRisk)
	}
}

func TestProgressProratedTargetBRG5(t *testing.T) {
	cases := []struct {
		name      string
		goal      GoalChange
		since     string
		today     string
		target    int
		days      int
		partial   bool
		periodBeg string
	}{
		{"weekly 3 joined Thursday", weekly(3, "2026-11-01"), "2026-11-26", "2026-11-26", 2, 3, true, "2026-11-26"},
		{"monthly 8 joined 25 Nov", monthly(8, "2026-11-01"), "2026-11-25", "2026-11-25", 2, 6, true, "2026-11-25"},
		{"never more than the days left", weekly(7, "2026-11-01"), "2026-11-27", "2026-11-27", 2, 2, true, "2026-11-27"},
		{"at least one", weekly(1, "2026-11-01"), "2026-11-28", "2026-11-28", 1, 1, true, "2026-11-28"},
		{"full week keeps the full target", weekly(3, "2026-11-01"), "2026-11-01", "2026-11-25", 3, 7, false, "2026-11-22"},
		// E16: a club created on Wednesday; Sunday–Tuesday are outside the period.
		{"E16 club created Wednesday", weekly(3, "2026-11-25"), "2026-11-25", "2026-11-25", 2, 4, true, "2026-11-25"},
		// E16.3: a full February keeps the monthly target.
		{"E16.3 February", monthly(4, "2027-01-01"), "2027-01-01", "2027-02-10", 4, 28, false, "2027-02-01"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cur := mustCurrent(t, compute([]GoalChange{c.goal}, c.since, c.today, nil))
			if cur.Target != c.target || cur.Days != c.days || cur.Partial != c.partial || ymd(cur.Start) != c.periodBeg {
				t.Errorf("got target=%d days=%d partial=%v start=%s, want %d %d %v %s",
					cur.Target, cur.Days, cur.Partial, ymd(cur.Start), c.target, c.days, c.partial, c.periodBeg)
			}
		})
	}
}

func TestProgressClosingPeriodBRG3(t *testing.T) {
	goals := []GoalChange{weekly(3, "2026-10-18")}
	lastWeek := days("2026-11-23", "2026-11-25") // 2/3 in the week of 11-22

	t.Run("still closing on the day after it ends", func(t *testing.T) {
		p := compute(goals, "2026-10-18", "2026-11-29", append(append([]time.Time{}, fiveMetWeeks...), lastWeek...))
		prev := periodStarting(t, p, "2026-11-22")
		if prev.Status != PeriodClosing || prev.Reached {
			t.Fatalf("week of 11-22: status=%q reached=%v, want closing and not reached", prev.Status, prev.Reached)
		}
		if p.Streak.Current != 0 || p.Streak.Longest != 5 {
			t.Errorf("Streak current=%d longest=%d, want 0 and 5 (an unreached closing period breaks it until backdated, [C #41])", p.Streak.Current, p.Streak.Longest)
		}
	})

	t.Run("E16.1 backdating Saturday reaches the goal and extends the streak", func(t *testing.T) {
		checkIns := append(append(append([]time.Time{}, fiveMetWeeks...), lastWeek...), d("2026-11-28"))
		p := compute(goals, "2026-10-18", "2026-11-29", checkIns)
		prev := periodStarting(t, p, "2026-11-22")
		if !prev.Reached || prev.Status != PeriodClosing {
			t.Fatalf("week of 11-22: status=%q reached=%v, want closing and reached", prev.Status, prev.Reached)
		}
		if p.Streak.Current != 6 {
			t.Errorf("Streak = %d, want 6", p.Streak.Current)
		}
	})

	t.Run("decided as missed once the backdate window is over", func(t *testing.T) {
		p := compute(goals, "2026-10-18", "2026-11-30", append(append([]time.Time{}, fiveMetWeeks...), lastWeek...))
		prev := periodStarting(t, p, "2026-11-22")
		if prev.Status != PeriodMissed {
			t.Fatalf("week of 11-22: status=%q, want missed", prev.Status)
		}
		if p.Streak.Current != 0 || p.Streak.Longest != 5 {
			t.Errorf("Streak current=%d longest=%d, want 0 and 5", p.Streak.Current, p.Streak.Longest)
		}
	})
}

func TestProgressStreakBRS2(t *testing.T) {
	goals := []GoalChange{weekly(3, "2026-10-18")}

	wed := compute(goals, "2026-10-18", "2026-11-25", append(append([]time.Time{}, fiveMetWeeks...), d("2026-11-23")))
	if wed.Streak.Current != 5 {
		t.Errorf("Wednesday 1/3: Streak = %d, want 5", wed.Streak.Current)
	}

	fri := compute(goals, "2026-10-18", "2026-11-27",
		append(append([]time.Time{}, fiveMetWeeks...), days("2026-11-23", "2026-11-25", "2026-11-27")...))
	if fri.Streak.Current != 6 {
		t.Errorf("Friday 3/3: Streak = %d, want 6", fri.Streak.Current)
	}
	if fri.Streak.Longest != 6 {
		t.Errorf("Longest = %d, want 6", fri.Streak.Longest)
	}
}

func TestProgressMissedPeriodResetsStreakBRS3(t *testing.T) {
	// Three met weeks, then the week of 11-08 with only 2/3.
	checkIns := days(
		"2026-10-19", "2026-10-20", "2026-10-21",
		"2026-10-26", "2026-10-27", "2026-10-28",
		"2026-11-02", "2026-11-03", "2026-11-04",
		"2026-11-09", "2026-11-10",
	)
	p := compute([]GoalChange{weekly(3, "2026-10-18")}, "2026-10-18", "2026-11-17", checkIns)
	if p.Streak.Current != 0 {
		t.Errorf("Streak = %d, want 0", p.Streak.Current)
	}
	if p.Streak.Longest != 3 {
		t.Errorf("Longest = %d, want 3", p.Streak.Longest)
	}
}

func TestProgressRejoinStartsOverBRS4(t *testing.T) {
	// Five met weeks before leaving; rejoined on Thursday 11-26.
	checkIns := append(append([]time.Time{}, fiveMetWeeks...), days("2026-11-26", "2026-11-27")...)
	p := compute([]GoalChange{weekly(3, "2026-10-18")}, "2026-11-26", "2026-11-27", checkIns)

	if len(p.Periods) != 1 {
		t.Fatalf("got %d periods, want 1 (only since the latest join)", len(p.Periods))
	}
	cur := mustCurrent(t, p)
	if cur.Target != 2 || cur.Count != 2 || !cur.Reached {
		t.Errorf("first period after rejoin: target=%d count=%d reached=%v, want 2 2 true", cur.Target, cur.Count, cur.Reached)
	}
	if p.Streak.Current != 1 || p.Streak.Longest != 1 {
		t.Errorf("Streak current=%d longest=%d, want 1 and 1", p.Streak.Current, p.Streak.Longest)
	}
}

func TestProgressTargetChangeSameTypeBRS6(t *testing.T) {
	// 3/week until 11-08, then 2/week. Old weeks are judged by their own target (US-7.2 AC3.1).
	goals := []GoalChange{weekly(3, "2026-10-18"), weekly(2, "2026-11-08")}
	checkIns := days(
		"2026-10-19", "2026-10-20", // 2/3 → missed under the old target
		"2026-10-26", "2026-10-27", "2026-10-28",
		"2026-11-02", "2026-11-03", "2026-11-04",
		"2026-11-09", "2026-11-10", // 2/2 under the new target
		"2026-11-16", "2026-11-17",
	)
	p := compute(goals, "2026-10-18", "2026-11-23", checkIns)

	if periodStarting(t, p, "2026-10-18").Status != PeriodMissed {
		t.Errorf("week of 10-18 (2/3): status=%q, want missed", periodStarting(t, p, "2026-10-18").Status)
	}
	if w := periodStarting(t, p, "2026-11-08"); w.Target != 2 || w.Status != PeriodMet {
		t.Errorf("week of 11-08: target=%d status=%q, want 2 met", w.Target, w.Status)
	}
	if p.Streak.Current != 4 {
		t.Errorf("Streak = %d, want 4 (a target change keeps counting)", p.Streak.Current)
	}
	if len(p.PastStreaks) != 0 {
		t.Errorf("PastStreaks = %d, want 0 (same goal type)", len(p.PastStreaks))
	}
}

func TestProgressGoalTypeChangeE16_2(t *testing.T) {
	// Wed 2026-12-02: 3/week → 8/month, effective Sunday 12-06 (NextPeriodStart).
	goals := []GoalChange{weekly(3, "2026-11-01"), monthly(8, "2026-12-06")}
	checkIns := days(
		"2026-11-02", "2026-11-03", "2026-11-04",
		"2026-11-09", "2026-11-10", "2026-11-11",
		"2026-11-16", "2026-11-17", "2026-11-18",
		"2026-11-23", "2026-11-24", "2026-11-25",
		"2026-11-30", "2026-12-01", "2026-12-02",
	)

	t.Run("this week still uses 3 per week", func(t *testing.T) {
		p := compute(goals, "2026-11-01", "2026-12-02", checkIns)
		cur := mustCurrent(t, p)
		if cur.GoalType != "weekly" || cur.Target != 3 || ymd(cur.End) != "2026-12-05" {
			t.Errorf("current: %s target=%d end=%s, want weekly 3 ending 2026-12-05", cur.GoalType, cur.Target, ymd(cur.End))
		}
		if p.Streak.GoalType != "weekly" || p.Streak.Current != 5 {
			t.Errorf("Streak %s %d, want weekly 5", p.Streak.GoalType, p.Streak.Current)
		}
	})

	t.Run("Sunday to month end is a partial monthly period", func(t *testing.T) {
		p := compute(goals, "2026-11-01", "2026-12-07", checkIns)
		cur := mustCurrent(t, p)
		// 26 of 31 days: ceil(8 × 26 / 31) = ceil(6.7) = 7.
		if cur.GoalType != "monthly" || cur.Target != 7 || !cur.Partial ||
			ymd(cur.Start) != "2026-12-06" || ymd(cur.End) != "2026-12-31" {
			t.Errorf("current: %s target=%d partial=%v %s..%s, want monthly 7 partial 2026-12-06..2026-12-31",
				cur.GoalType, cur.Target, cur.Partial, ymd(cur.Start), ymd(cur.End))
		}
		if p.Streak.GoalType != "monthly" || p.Streak.Current != 0 {
			t.Errorf("Streak %s %d, want monthly 0", p.Streak.GoalType, p.Streak.Current)
		}
		if len(p.PastStreaks) != 1 || p.PastStreaks[0].GoalType != "weekly" || p.PastStreaks[0].Current != 5 {
			t.Errorf("PastStreaks = %+v, want one weekly streak of 5", p.PastStreaks)
		}
	})

	t.Run("the full monthly period starts on the 1st", func(t *testing.T) {
		cur := mustCurrent(t, compute(goals, "2026-11-01", "2027-01-05", checkIns))
		if cur.Target != 8 || cur.Partial || ymd(cur.Start) != "2027-01-01" {
			t.Errorf("current: target=%d partial=%v start=%s, want 8 full from 2027-01-01", cur.Target, cur.Partial, ymd(cur.Start))
		}
	})
}

func TestProgressMonthlyToWeeklyFirstWeekIsPartialBRG6(t *testing.T) {
	// 8/month → 3/week effective Friday 2027-01-01: the first week is Fri–Sat only.
	goals := []GoalChange{monthly(8, "2026-12-01"), weekly(3, "2027-01-01")}
	cur := mustCurrent(t, compute(goals, "2026-12-01", "2027-01-02", nil))
	if cur.GoalType != "weekly" || cur.Days != 2 || cur.Target != 1 || !cur.Partial {
		t.Errorf("current: %s days=%d target=%d partial=%v, want weekly 2 days target 1 partial",
			cur.GoalType, cur.Days, cur.Target, cur.Partial)
	}
}

func TestProgressDailyStreak(t *testing.T) {
	// 11-23 missed; 11-24 met; 11-25 met but still closing; today 11-26 not yet.
	p := compute([]GoalChange{daily("2026-11-20")}, "2026-11-20", "2026-11-26",
		days("2026-11-20", "2026-11-21", "2026-11-22", "2026-11-24", "2026-11-25"))
	if p.Streak.Current != 2 {
		t.Errorf("Streak = %d, want 2 (a reached closing period counts at once)", p.Streak.Current)
	}
	if p.Streak.Longest != 3 {
		t.Errorf("Longest = %d, want 3", p.Streak.Longest)
	}
}

func TestProgressLongestStreakReachedOn(t *testing.T) {
	// Weeks: met, met, met (3rd check-in Wed 11-04), missed, met. Longest 3 first reached on 11-04.
	checkIns := days(
		"2026-10-19", "2026-10-20", "2026-10-21",
		"2026-10-26", "2026-10-27", "2026-10-28",
		"2026-11-02", "2026-11-03", "2026-11-04",
		"2026-11-09",
		"2026-11-16", "2026-11-17", "2026-11-18",
	)
	p := compute([]GoalChange{weekly(3, "2026-10-18")}, "2026-10-18", "2026-11-24", checkIns)
	if p.Streak.Current != 1 || p.Streak.Longest != 3 {
		t.Fatalf("Streak current=%d longest=%d, want 1 and 3", p.Streak.Current, p.Streak.Longest)
	}
	if p.Streak.LongestReachedOn == nil || ymd(*p.Streak.LongestReachedOn) != "2026-11-04" {
		t.Errorf("LongestReachedOn = %v, want 2026-11-04", p.Streak.LongestReachedOn)
	}
}

func TestProgressCounting(t *testing.T) {
	goals := []GoalChange{weekly(3, "2026-11-01")}

	t.Run("check-ins above the target still count, reached on the 3rd", func(t *testing.T) {
		cur := mustCurrent(t, compute(goals, "2026-11-01", "2026-11-27",
			days("2026-11-22", "2026-11-23", "2026-11-24", "2026-11-25", "2026-11-26")))
		if cur.Count != 5 || !cur.Reached || cur.ReachedOn == nil || ymd(*cur.ReachedOn) != "2026-11-24" {
			t.Errorf("count=%d reached=%v reachedOn=%v, want 5 true 2026-11-24", cur.Count, cur.Reached, cur.ReachedOn)
		}
	})

	t.Run("one per day at most", func(t *testing.T) {
		twice := []time.Time{
			time.Date(2026, 11, 23, 7, 0, 0, 0, bkk),
			time.Date(2026, 11, 23, 21, 0, 0, 0, bkk),
		}
		cur := mustCurrent(t, compute(goals, "2026-11-01", "2026-11-24", twice))
		if cur.Count != 1 {
			t.Errorf("count = %d, want 1", cur.Count)
		}
	})

	t.Run("ignores check-ins before joining and after today", func(t *testing.T) {
		cur := mustCurrent(t, compute(goals, "2026-11-24", "2026-11-25", days("2026-11-23", "2026-11-24", "2026-11-26")))
		if cur.Count != 1 {
			t.Errorf("count = %d, want 1", cur.Count)
		}
	})

	t.Run("days follow the server timezone, not UTC (BR-T)", func(t *testing.T) {
		// Today is an instant: 18:00 UTC on 11-25 is already 11-26 in Bangkok.
		// Check-ins are DATE values (11-26, as pgx returns it: UTC midnight).
		dates := []time.Time{time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)}
		p := ComputeProgress(ProgressInput{
			Goals:       goals,
			MemberSince: d("2026-11-01"),
			CheckIns:    dates,
			Today:       time.Date(2026, 11, 25, 18, 0, 0, 0, time.UTC), // 01:00 on 11-26 in Bangkok
			Location:    bkk,
		})
		cur := mustCurrent(t, p)
		if cur.Count != 1 || !p.CheckedInToday {
			t.Errorf("count=%d checkedInToday=%v, want 1 true", cur.Count, p.CheckedInToday)
		}
	})
}

func TestProgressBeforeMembershipHasNoPeriods(t *testing.T) {
	p := compute([]GoalChange{weekly(3, "2026-11-01")}, "2026-11-26", "2026-11-25", nil)
	if p.Current != nil || len(p.Periods) != 0 {
		t.Errorf("got %d periods, current=%v, want none", len(p.Periods), p.Current)
	}
}

func TestProgressIgnoresPendingGoal(t *testing.T) {
	// A goal change that takes effect next Sunday must not affect this week.
	goals := []GoalChange{weekly(3, "2026-11-01"), daily("2026-11-29")}
	p := compute(goals, "2026-11-01", "2026-11-25", nil)
	cur := mustCurrent(t, p)
	if cur.GoalType != "weekly" || cur.Target != 3 || p.Streak.GoalType != "weekly" {
		t.Errorf("current %s target=%d streak type %s, want weekly 3 weekly", cur.GoalType, cur.Target, p.Streak.GoalType)
	}
}

// Issue 027 / [C #41]: Streak counts only periods that really are consecutive.
// An unreached period that can still be backdated breaks the streak for now;
// backdating it puts the run back together (BR-S5).
func TestProgressUnreachedClosingPeriodBreaksUntilBackdated(t *testing.T) {
	cases := []struct {
		name, since, today string
		checkIns           []string
		current, longest   int
	}{
		{"missed yesterday, today not yet", "2026-12-01", "2026-12-07",
			[]string{"2026-12-01", "2026-12-02", "2026-12-03", "2026-12-04", "2026-12-05"}, 0, 5},
		{"missed yesterday, done today", "2026-12-01", "2026-12-07",
			[]string{"2026-12-01", "2026-12-02", "2026-12-03", "2026-12-04", "2026-12-05", "2026-12-07"}, 1, 5},
		{"yesterday backdated", "2026-12-01", "2026-12-07",
			[]string{"2026-12-01", "2026-12-02", "2026-12-03", "2026-12-04", "2026-12-05", "2026-12-06", "2026-12-07"}, 7, 7},
		{"missed two days, nothing backdated yet", "2026-12-01", "2026-12-08",
			[]string{"2026-12-01", "2026-12-02", "2026-12-03", "2026-12-04", "2026-12-05"}, 0, 5},
		{"missed two days, backdated yesterday and done today", "2026-12-01", "2026-12-08",
			[]string{"2026-12-01", "2026-12-02", "2026-12-03", "2026-12-04", "2026-12-05", "2026-12-07", "2026-12-08"}, 2, 5},
		{"joined yesterday, missed it, done today", "2026-12-06", "2026-12-07",
			[]string{"2026-12-07"}, 1, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := compute([]GoalChange{daily(c.since)}, c.since, c.today, days(c.checkIns...))
			if p.Streak.Current != c.current || p.Streak.Longest != c.longest {
				t.Fatalf("Current=%d Longest=%d, want %d and %d", p.Streak.Current, p.Streak.Longest, c.current, c.longest)
			}
		})
	}
	t.Run("monthly: last month short and still closing on the 1st", func(t *testing.T) {
		p := compute([]GoalChange{monthly(1, "2026-10-01")}, "2026-10-01", "2026-12-01", days("2026-10-05"))
		if p.Streak.Current != 0 || p.Streak.Longest != 1 {
			t.Fatalf("Current=%d Longest=%d, want 0 and 1", p.Streak.Current, p.Streak.Longest)
		}
	})
	t.Run("goal type changed while the old type's last period is closing", func(t *testing.T) {
		// 1/week met for weeks of 11-01, 11-08, 11-15; week of 11-22 short; daily from Sun 11-29.
		goals := []GoalChange{weekly(1, "2026-11-01"), daily("2026-11-29")}
		p := compute(goals, "2026-11-01", "2026-11-29", days("2026-11-02", "2026-11-09", "2026-11-16"))
		if len(p.PastStreaks) != 1 || p.PastStreaks[0].Current != 0 || p.PastStreaks[0].Longest != 3 {
			t.Fatalf("PastStreaks = %+v, want one weekly streak with Current 0 and Longest 3", p.PastStreaks)
		}
	})
	t.Run("weekly: last week short and still closing, this week reached on Sunday", func(t *testing.T) {
		// Weeks of 11-01, 11-08, 11-15 met (1/week); week of 11-22 0/1 and still closing on Sun 11-29.
		p := compute([]GoalChange{weekly(1, "2026-11-01")}, "2026-11-01", "2026-11-29",
			days("2026-11-02", "2026-11-09", "2026-11-16", "2026-11-29"))
		if p.Streak.Current != 1 || p.Streak.Longest != 3 {
			t.Fatalf("Current=%d Longest=%d, want 1 and 3", p.Streak.Current, p.Streak.Longest)
		}
	})
}

// Issue 027: DATE columns come back from Postgres as UTC midnight. The engine
// must read them as calendar days, which only happened to work east of UTC.
func TestProgressReadsDBDatesAsCalendarDaysInAnyTimezone(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip("no tzdata")
	}
	utcDay := func(s string) time.Time {
		x, _ := time.Parse("2006-01-02", s)
		return x // what pgx returns for a DATE
	}
	p := ComputeProgress(ProgressInput{
		Goals:       []GoalChange{{GoalType: "daily", Target: 1, EffectiveFrom: utcDay("2026-11-01")}},
		MemberSince: time.Date(2026, 11, 1, 9, 0, 0, 0, ny), // joined_at is an instant
		CheckIns:    []time.Time{utcDay("2026-11-24"), utcDay("2026-11-25")},
		Today:       time.Date(2026, 11, 25, 0, 0, 0, 0, ny),
		Location:    ny,
	})
	if !p.CheckedInToday {
		t.Fatal("today's check-in not counted as today")
	}
	if first := p.Periods[0]; ymd(first.Start) != "2026-11-01" {
		t.Fatalf("first period starts %s, want 2026-11-01", ymd(first.Start))
	}
	if p.Streak.Current != 2 {
		t.Fatalf("Streak = %d, want 2", p.Streak.Current)
	}
}
