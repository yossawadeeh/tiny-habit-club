package utils

import (
	"testing"
	"time"
)

func bangkok(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func TestDateIn(t *testing.T) {
	loc := bangkok(t)
	tests := []struct {
		name string
		in   time.Time
		want string
	}{
		{"23:59 Bangkok stays same day", time.Date(2026, 11, 25, 23, 59, 59, 0, loc), "2026-11-25"},
		{"00:00 Bangkok is the new day", time.Date(2026, 11, 26, 0, 0, 0, 0, loc), "2026-11-26"},
		{"UTC 17:00 is next day in Bangkok", time.Date(2026, 11, 25, 17, 0, 0, 0, time.UTC), "2026-11-26"},
		{"UTC 16:59 is same day in Bangkok", time.Date(2026, 11, 25, 16, 59, 59, 0, time.UTC), "2026-11-25"},
		{"month boundary", time.Date(2026, 11, 30, 17, 30, 0, 0, time.UTC), "2026-12-01"},
		{"year boundary", time.Date(2026, 12, 31, 17, 0, 0, 0, time.UTC), "2027-01-01"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DateIn(tt.in, loc)
			if s := got.Format("2006-01-02"); s != tt.want {
				t.Fatalf("DateIn = %s, want %s", s, tt.want)
			}
			if got.Location() != loc || got.Hour() != 0 || got.Minute() != 0 {
				t.Fatalf("want midnight in Bangkok, got %v", got)
			}
		})
	}
}

func TestTodayUsesInjectedClock(t *testing.T) {
	loc := bangkok(t)
	clock := &FixedClock{T: time.Date(2026, 11, 25, 16, 59, 0, 0, time.UTC)}
	if got := Today(clock, loc).Format("2006-01-02"); got != "2026-11-25" {
		t.Fatalf("Today = %s, want 2026-11-25", got)
	}
	clock.Advance(time.Minute)
	if got := Today(clock, loc).Format("2006-01-02"); got != "2026-11-26" {
		t.Fatalf("after advance Today = %s, want 2026-11-26", got)
	}
}
