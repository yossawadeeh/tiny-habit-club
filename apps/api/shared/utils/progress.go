package utils

import "time"

// GoalChange is one row of a club's goal history (club_goals).
type GoalChange struct {
	GoalType      string
	Target        int
	EffectiveFrom time.Time
}

// ProgressInput is everything ComputeProgress needs for one member of one club.
//
// Goal EffectiveFrom dates and CheckIns are calendar days (DATE columns): only
// their year/month/day is used, whatever location they carry (pgx returns
// UTC midnight). MemberSince must be the instant of the latest join
// (joined_at), never a DATE such as the club's start_date: the club's start is
// already the first goal's EffectiveFrom, and the engine starts at the later
// of the two. Today must be an instant or midnight in Location (utils.Today).
// Both are read in Location.
type ProgressInput struct {
	Goals       []GoalChange
	MemberSince time.Time
	CheckIns    []time.Time
	Today       time.Time
	Location    *time.Location
}

// PeriodStatus is the state of a period (BR-G3).
type PeriodStatus string

const (
	PeriodActive  PeriodStatus = "active"
	PeriodClosing PeriodStatus = "closing"
	PeriodMet     PeriodStatus = "met"
	PeriodMissed  PeriodStatus = "missed"
)

// Badge is the status shown for the current period (BR-G4, US-7.1 AC2).
type Badge string

const (
	BadgeNone       Badge = ""
	BadgeReached    Badge = "reached"
	BadgeAtRisk     Badge = "at_risk"
	BadgeFailed     Badge = "failed"
	BadgeNotStarted Badge = "not_started"
)

// Period is one goal period of a member.
type Period struct {
	GoalType   string
	Start, End time.Time
	Days       int
	FullDays   int
	FullTarget int
	Target     int
	Partial    bool
	Count      int
	Reached    bool
	ReachedOn  *time.Time
	Status     PeriodStatus
	// OverGoal are the check-in days after Count reached Target, shown as
	// "เกินเป้า ✨" (US-6.1 AC3). A daily period never has any.
	OverGoal []time.Time
}

// Streak is the streak of one goal type.
type Streak struct {
	GoalType         string
	Current          int
	Longest          int
	LongestReachedOn *time.Time
}

// Progress is the result of ComputeProgress.
type Progress struct {
	Periods        []Period
	Current        *Period
	Badge          Badge
	DaysLeft       int
	Missing        int
	CheckedInToday bool
	Streak         Streak
	PastStreaks    []Streak
}

// ComputeProgress derives a member's periods, current-period badge and
// streaks from history alone (BR-S5): nothing is stored, so a backdated or
// cancelled check-in is reflected the next time this runs.
//
// Periods start at the later of the first goal's EffectiveFrom (the club's
// start) and MemberSince (the latest join, BR-S4), and run up to the period
// containing Today.
// Goal changes whose EffectiveFrom is after Today (pending, US-3.2 AC2) are
// ignored. All times are reduced to calendar days in Location (BR-T).
func ComputeProgress(in ProgressInput) Progress {
	loc := in.Location
	if loc == nil {
		loc = in.Today.Location()
	}
	today := DateIn(in.Today, loc)
	since := DateIn(in.MemberSince, loc)
	goals := normalizeGoals(in.Goals, loc)

	var out Progress
	if len(goals) == 0 {
		return out
	}
	if since.Before(goals[0].EffectiveFrom) {
		since = goals[0].EffectiveFrom
	}
	if today.Before(since) {
		return out
	}

	checked := make(map[time.Time]bool, len(in.CheckIns))
	for _, c := range in.CheckIns {
		day := calendarDay(c, loc)
		if !day.Before(since) && !day.After(today) {
			checked[day] = true
		}
	}
	out.CheckedInToday = checked[today]

	for i, g := range goals {
		segStart := g.EffectiveFrom
		if segStart.Before(since) {
			segStart = since
		}
		var segEnd time.Time // exclusive; zero = open-ended
		if i+1 < len(goals) {
			segEnd = goals[i+1].EffectiveFrom
			if !segEnd.After(segStart) {
				continue
			}
		}
		for day := segStart; !day.After(today) && (segEnd.IsZero() || day.Before(segEnd)); {
			end := NextPeriodStart(g.GoalType, day)
			if !segEnd.IsZero() && segEnd.Before(end) {
				end = segEnd
			}
			out.Periods = append(out.Periods, buildPeriod(g, day, end, today, checked))
			day = end
		}
	}

	if n := len(out.Periods); n > 0 && out.Periods[n-1].Status == PeriodActive {
		out.Current = &out.Periods[n-1]
		out.DaysLeft = daysBetween(today, out.Current.End) + 1
		out.Missing = max(out.Current.Target-out.Current.Count, 0)
		out.Badge = badgeFor(*out.Current, out.DaysLeft, out.Missing, out.CheckedInToday)
	}
	out.Streak, out.PastStreaks = streaks(out.Periods)
	return out
}

// normalizeGoals reduces EffectiveFrom to days, sorts by it and keeps only the
// last change for a given day.
func normalizeGoals(in []GoalChange, loc *time.Location) []GoalChange {
	goals := make([]GoalChange, 0, len(in))
	for _, g := range in {
		g.EffectiveFrom = calendarDay(g.EffectiveFrom, loc)
		goals = append(goals, g)
	}
	// Stable insertion sort: histories are a handful of rows.
	for i := 1; i < len(goals); i++ {
		for j := i; j > 0 && goals[j].EffectiveFrom.Before(goals[j-1].EffectiveFrom); j-- {
			goals[j], goals[j-1] = goals[j-1], goals[j]
		}
	}
	out := goals[:0]
	for _, g := range goals {
		if n := len(out); n > 0 && out[n-1].EffectiveFrom.Equal(g.EffectiveFrom) {
			out[n-1] = g
			continue
		}
		out = append(out, g)
	}
	return out
}

// buildPeriod builds the period [start, end) of goal g.
func buildPeriod(g GoalChange, start, end, today time.Time, checked map[time.Time]bool) Period {
	natural := PeriodStart(g.GoalType, start)
	fullDays := daysBetween(natural, NextPeriodStart(g.GoalType, start))
	p := Period{
		GoalType:   g.GoalType,
		Start:      start,
		End:        end.AddDate(0, 0, -1),
		Days:       daysBetween(start, end),
		FullDays:   fullDays,
		FullTarget: g.Target,
	}
	p.Partial = p.Days < fullDays
	p.Target = proratedTarget(g.Target, p.Days, fullDays)

	for day := start; day.Before(end); day = day.AddDate(0, 0, 1) {
		if !checked[day] {
			continue
		}
		p.Count++
		if p.Count == p.Target {
			reachedOn := day
			p.ReachedOn = &reachedOn
		}
		if p.Count > p.Target {
			p.OverGoal = append(p.OverGoal, day)
		}
	}
	p.Reached = p.Count >= p.Target

	switch closesOn := p.End.AddDate(0, 0, 1); {
	case !today.After(p.End):
		p.Status = PeriodActive
	case today.Equal(closesOn): // the last day can still be backdated (BR-G3, BR-C3)
		p.Status = PeriodClosing
	case p.Reached:
		p.Status = PeriodMet
	default:
		p.Status = PeriodMissed
	}
	return p
}

// proratedTarget is BR-G5: a partial period needs ceil(target × days / fullDays),
// at least 1 and never more than the days available.
func proratedTarget(target, days, fullDays int) int {
	if days >= fullDays {
		return target
	}
	t := (target*days + fullDays - 1) / fullDays
	return min(max(t, 1), days)
}

// badgeFor is BR-G4 for the current period. Days left count today only when
// the member has not checked in today.
func badgeFor(p Period, daysLeft, missing int, checkedInToday bool) Badge {
	if p.Reached {
		return BadgeReached
	}
	available := daysLeft
	if checkedInToday {
		available--
	}
	switch {
	case available < missing:
		return BadgeFailed
	case available <= missing:
		return BadgeAtRisk
	case p.Count == 0:
		return BadgeNotStarted
	default:
		return BadgeNone
	}
}

// streaks is BR-S1–S6. Periods are grouped into runs of the same goal type: a
// type change starts a new streak at 0 and the old one becomes history. A
// reached period counts at once, even if still active or closing. The active
// period never breaks the streak (BR-S2), but an unreached one that is over
// does, even while it can still be backdated ([C #41]): the streak counts only
// periods that really are consecutive, and backdating rebuilds it (BR-S5).
func streaks(periods []Period) (current Streak, past []Streak) {
	var s Streak
	run := 0
	for i, p := range periods {
		if i == 0 || p.GoalType != periods[i-1].GoalType {
			if i > 0 {
				s.Current = run
				past = append(past, s)
			}
			s = Streak{GoalType: p.GoalType}
			run = 0
		}
		switch {
		case p.Reached:
			run++
			if run > s.Longest {
				s.Longest = run
				s.LongestReachedOn = p.ReachedOn
			}
		case p.Status == PeriodMissed, p.Status == PeriodClosing:
			run = 0
		}
	}
	s.Current = run
	return s, past
}

// calendarDay is the date written in t (its own year/month/day) as midnight in loc.
func calendarDay(t time.Time, loc *time.Location) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, loc)
}

// daysBetween counts calendar days from a to b (both midnights in one location).
func daysBetween(a, b time.Time) int {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	ua := time.Date(ay, am, ad, 0, 0, 0, 0, time.UTC)
	ub := time.Date(by, bm, bd, 0, 0, 0, 0, time.UTC)
	return int(ub.Sub(ua).Hours() / 24)
}
