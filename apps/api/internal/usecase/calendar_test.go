package usecase_test

import (
	"testing"
	"time"

	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/shared/utils"
)

func TestCalendarTodayIsTheBangkokDate(t *testing.T) {
	clock := &utils.FixedClock{T: time.Date(2026, 11, 25, 16, 59, 59, 0, time.UTC)} // 23:59:59 in Bangkok
	uc := usecase.NewCalendarUsecase(testConfig(t), clock)
	if got := uc.Today().Format("2006-01-02"); got != "2026-11-25" {
		t.Fatalf("today = %s, want 2026-11-25", got)
	}
	clock.T = clock.T.Add(time.Second) // 00:00 on the 26th in Bangkok, still the 25th in UTC
	if got := uc.Today().Format("2006-01-02"); got != "2026-11-26" {
		t.Fatalf("today = %s, want 2026-11-26", got)
	}
}
