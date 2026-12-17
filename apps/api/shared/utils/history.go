package utils

import (
	"sort"
	"time"
)

// Membership is one join of a member (one club_members row).
type Membership struct {
	JoinedAt time.Time
	LeftAt   *time.Time // nil while still a member
}

// HistoryCheckIn is a check-in as the history calendar needs it.
type HistoryCheckIn struct {
	Day       time.Time // calendar day (DATE column)
	Backdated bool
}

// DayState is one cell of the history calendar (US-7.2 AC3).
type DayState string

const (
	// DayNotMember ➖: before the club started, before joining, or between
	// leaving and rejoining (E13, E16).
	DayNotMember DayState = "not_member"
	DayCheckedIn DayState = "checked_in" // ✅ checked in on the day
	DayBackdated DayState = "backdated"  // ↩ checked in the day after (BR-C3)
	DayMissed    DayState = "missed"     // a member that day, no check-in
	DayToday     DayState = "today"      // ⏳ today, checked in or not
	DayFuture    DayState = "future"     // after today
)

// HistoryInput is one member's history in one club for one month.
type HistoryInput struct {
	Goals []GoalChange
	// Memberships: every join of the member, in any order. The streak comes
	// from the latest one, which should still be open.
	Memberships []Membership
	CheckIns    []HistoryCheckIn
	Month       time.Time // any day of the month
	Today       time.Time
	Location    *time.Location
}

// HistoryDay is one day of the month.
type HistoryDay struct {
	Date  time.Time
	State DayState
	// OverGoal: the check-in on this day came after its period's goal was
	// reached (US-6.1 AC3).
	OverGoal bool
}

// History is the result of MonthHistory.
type History struct {
	Days []HistoryDay // every day of the month
	// Periods that overlap the month, oldest first, each judged by its own
	// goal (US-7.2 AC3.1). A period cut short by leaving the club is left out.
	Periods []Period
	// Streak is since the latest join (BR-S4, US-7.2 AC1–AC2, E13).
	Streak Streak
	// FirstMonth is the first day of the earliest month the member was in the
	// club (the club's start or the first join, whichever is later).
	FirstMonth time.Time
}

// MonthHistory builds a member's calendar for one month (US-7.2 AC3). The
// periods and the streak come from ComputeProgress, run once per membership:
// the latest join gives the streak (BR-S4), earlier joins only give the
// history that stays visible after rejoining (E13).
func MonthHistory(in HistoryInput) History {
	loc := in.Location
	if loc == nil {
		loc = in.Today.Location()
	}
	today := DateIn(in.Today, loc)
	monthStart := time.Date(in.Month.Year(), in.Month.Month(), 1, 0, 0, 0, 0, loc)
	monthEnd := monthStart.AddDate(0, 1, -1)
	goals := normalizeGoals(in.Goals, loc)

	type span struct {
		from, to time.Time // calendar days, inclusive; to is zero while open
		m        Membership
	}
	spans := make([]span, 0, len(in.Memberships))
	for _, m := range in.Memberships {
		s := span{from: DateIn(m.JoinedAt, loc), m: m}
		if m.LeftAt != nil {
			s.to = DateIn(*m.LeftAt, loc)
		}
		spans = append(spans, s)
	}
	sort.SliceStable(spans, func(i, j int) bool { return spans[i].from.Before(spans[j].from) })

	var clubStart time.Time
	if len(goals) > 0 {
		clubStart = goals[0].EffectiveFrom
	}
	isMember := func(day time.Time) bool {
		if len(goals) == 0 || day.Before(clubStart) {
			return false
		}
		for _, s := range spans {
			if !day.Before(s.from) && (s.to.IsZero() || !day.After(s.to)) {
				return true
			}
		}
		return false
	}

	byDay := make(map[time.Time]HistoryCheckIn, len(in.CheckIns))
	for _, c := range in.CheckIns {
		c.Day = calendarDay(c.Day, loc)
		byDay[c.Day] = c
	}

	var out History
	if len(spans) > 0 {
		first := spans[0].from
		if first.Before(clubStart) {
			first = clubStart
		}
		out.FirstMonth = time.Date(first.Year(), first.Month(), 1, 0, 0, 0, 0, loc)
	}
	for day := monthStart; !day.After(monthEnd); day = day.AddDate(0, 0, 1) {
		c, checked := byDay[day]
		state := DayMissed
		switch {
		case day.After(today):
			state = DayFuture
		case day.Equal(today):
			state = DayToday
		case checked && c.Backdated:
			state = DayBackdated
		case checked:
			state = DayCheckedIn
		case !isMember(day):
			state = DayNotMember
		}
		out.Days = append(out.Days, HistoryDay{Date: day, State: state})
	}

	over := map[time.Time]bool{}
	for i, s := range spans {
		var days []time.Time
		for day := range byDay {
			if !day.Before(s.from) && (s.to.IsZero() || !day.After(s.to)) {
				days = append(days, day)
			}
		}
		p := ComputeProgress(ProgressInput{
			Goals: in.Goals, MemberSince: s.m.JoinedAt, CheckIns: days, Today: today, Location: loc,
		})
		for _, per := range p.Periods {
			for _, day := range per.OverGoal {
				over[day] = true
			}
			if !s.to.IsZero() && per.End.After(s.to) {
				continue // cut short by leaving
			}
			if per.End.Before(monthStart) || per.Start.After(monthEnd) {
				continue
			}
			// An earlier membership can't be backdated any more (the member
			// left), so its last period is judged now rather than "closing".
			if !s.to.IsZero() && per.Status == PeriodClosing {
				per.Status = PeriodMissed
				if per.Reached {
					per.Status = PeriodMet
				}
			}
			out.Periods = append(out.Periods, per)
		}
		if i == len(spans)-1 && s.to.IsZero() {
			out.Streak = p.Streak
		}
	}
	for i := range out.Days {
		out.Days[i].OverGoal = over[out.Days[i].Date]
	}
	sort.SliceStable(out.Periods, func(i, j int) bool { return out.Periods[i].Start.Before(out.Periods[j].Start) })
	return out
}
