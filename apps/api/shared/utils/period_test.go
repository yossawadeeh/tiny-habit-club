package utils

import (
	"testing"
	"time"
)

func d(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02", s, bkk)
	if err != nil {
		panic(err)
	}
	return t
}

var bkk, _ = time.LoadLocation("Asia/Bangkok")

func TestPeriodStart(t *testing.T) {
	cases := []struct{ goal, day, want string }{
		{"daily", "2026-11-25", "2026-11-25"},
		{"weekly", "2026-11-25", "2026-11-22"}, // Wed → Sunday of the same week
		{"weekly", "2026-11-22", "2026-11-22"}, // Sunday is the first day
		{"weekly", "2026-11-28", "2026-11-22"}, // Saturday is the last day
		{"monthly", "2026-11-25", "2026-11-01"},
		{"monthly", "2026-11-01", "2026-11-01"},
	}
	for _, c := range cases {
		if got := PeriodStart(c.goal, d(c.day)).Format("2006-01-02"); got != c.want {
			t.Errorf("PeriodStart(%s, %s) = %s, want %s", c.goal, c.day, got, c.want)
		}
	}
}

func TestNextPeriodStart(t *testing.T) {
	cases := []struct{ goal, day, want string }{
		{"daily", "2026-11-25", "2026-11-26"},
		{"daily", "2026-12-31", "2027-01-01"},
		{"weekly", "2026-11-25", "2026-11-29"}, // PRD example: Wed → next Sunday
		{"weekly", "2026-11-28", "2026-11-29"}, // Saturday → tomorrow
		{"weekly", "2026-11-29", "2026-12-06"}, // Sunday → the Sunday after
		{"weekly", "2026-12-30", "2027-01-03"}, // across the year
		{"monthly", "2026-11-25", "2026-12-01"},
		{"monthly", "2026-11-30", "2026-12-01"},
		{"monthly", "2026-12-15", "2027-01-01"},
		{"monthly", "2027-02-28", "2027-03-01"},
		{"monthly", "2028-02-29", "2028-03-01"}, // leap year
		{"monthly", "2027-01-31", "2027-02-01"}, // no day-31 overflow into March
	}
	for _, c := range cases {
		if got := NextPeriodStart(c.goal, d(c.day)).Format("2006-01-02"); got != c.want {
			t.Errorf("NextPeriodStart(%s, %s) = %s, want %s", c.goal, c.day, got, c.want)
		}
	}
}

func TestPeriodDatesStayAtMidnightInTheirLocation(t *testing.T) {
	got := NextPeriodStart("weekly", d("2026-11-25"))
	if got.Location() != bkk || got.Hour() != 0 {
		t.Fatalf("got %v", got)
	}
}
