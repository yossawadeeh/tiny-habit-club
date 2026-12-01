package usecase_test

import (
	"context"
	"testing"
	"time"

	"tiny-habit-club/api/internal/usecase"
)

// at returns a UTC instant that is hh:mm on the given day in Bangkok.
func at(day string, hh, mm int) time.Time {
	t, _ := time.Parse("2006-01-02", day)
	return t.Add(time.Duration(hh-7)*time.Hour + time.Duration(mm)*time.Minute)
}

func createdClub(t *testing.T, e *clubEnv, goalType string, target int) string {
	t.Helper()
	in := validClub()
	in.GoalType, in.GoalTarget = goalType, target
	c, err := e.uc.Create(context.Background(), 7, in)
	if err != nil {
		t.Fatal(err)
	}
	return c.Club.PublicID
}

func pendingOf(t *testing.T, e *clubEnv, id string) (string, int, string) {
	t.Helper()
	c, err := e.uc.Get(context.Background(), 7, id)
	if err != nil {
		t.Fatal(err)
	}
	if c.PendingGoal == nil {
		return "", 0, ""
	}
	return c.PendingGoal.GoalType, c.PendingGoal.Target, c.PendingGoal.EffectiveFrom.Format("2006-01-02")
}

func TestChangeGoalStartsWithTheNextPeriodOfTheCurrentGoal(t *testing.T) {
	cases := []struct {
		name          string
		fromType      string
		fromTarget    int
		changeOn      string
		toType        string
		toTarget      int
		wantEffective string
	}{
		{"PRD example: Wed weekly→daily", "weekly", 3, "2026-11-25", "daily", 1, "2026-11-29"},
		{"weekly→monthly ends the week first", "weekly", 3, "2026-11-25", "monthly", 8, "2026-11-29"},
		{"monthly→weekly ends the month first", "monthly", 8, "2026-11-25", "weekly", 3, "2026-12-01"},
		{"change on Saturday (last day of week)", "weekly", 3, "2026-11-28", "weekly", 5, "2026-11-29"},
		{"change on last day of month", "monthly", 8, "2026-11-30", "monthly", 10, "2026-12-01"},
		{"change on 28 Feb", "monthly", 8, "2027-02-28", "monthly", 10, "2027-03-01"},
		{"daily→weekly starts tomorrow", "daily", 1, "2026-11-25", "weekly", 3, "2026-11-26"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newClubEnv(t)
			e.clock.T = at(c.changeOn, 9, 0)
			id := createdClub(t, e, c.fromType, c.fromTarget)
			got, err := e.uc.ChangeGoal(context.Background(), 7, id, c.toType, c.toTarget)
			if err != nil {
				t.Fatal(err)
			}
			if got.Goal.GoalType != c.fromType || got.Goal.Target != c.fromTarget {
				t.Fatalf("current goal changed to %+v; it must stay until the period ends", got.Goal)
			}
			typ, target, eff := pendingOf(t, e, id)
			if typ != c.toType || target != c.toTarget || eff != c.wantEffective {
				t.Fatalf("pending = %s %d from %s, want %s %d from %s", typ, target, eff, c.toType, c.toTarget, c.wantEffective)
			}
		})
	}
}

func TestChangeGoalUsesBangkokDateNearMidnight(t *testing.T) {
	e := newClubEnv(t)
	e.clock.T = at("2026-11-28", 23, 59) // Saturday 23:59 in Bangkok
	id := createdClub(t, e, "weekly", 3)
	if _, err := e.uc.ChangeGoal(context.Background(), 7, id, "daily", 1); err != nil {
		t.Fatal(err)
	}
	if _, _, eff := pendingOf(t, e, id); eff != "2026-11-29" {
		t.Fatalf("effective %s, want Sunday 2026-11-29", eff)
	}
}

func TestPendingGoalBecomesCurrentWhenItsDayComes(t *testing.T) {
	e := newClubEnv(t)
	e.clock.T = at("2026-11-25", 9, 0)
	id := createdClub(t, e, "weekly", 3)
	if _, err := e.uc.ChangeGoal(context.Background(), 7, id, "daily", 1); err != nil {
		t.Fatal(err)
	}
	e.clock.T = at("2026-11-29", 0, 0)
	c, err := e.uc.Get(context.Background(), 7, id)
	if err != nil {
		t.Fatal(err)
	}
	if c.Goal.GoalType != "daily" || c.PendingGoal != nil {
		t.Fatalf("on Sunday: goal=%+v pending=%+v", c.Goal, c.PendingGoal)
	}
}

func TestChangingAgainBeforeItStartsOverwritesThePendingGoal(t *testing.T) {
	e := newClubEnv(t)
	e.clock.T = at("2026-11-25", 9, 0)
	id := createdClub(t, e, "weekly", 3)
	ctx := context.Background()
	_, _ = e.uc.ChangeGoal(ctx, 7, id, "daily", 1)
	if _, err := e.uc.ChangeGoal(ctx, 7, id, "weekly", 5); err != nil {
		t.Fatal(err)
	}
	if typ, target, eff := pendingOf(t, e, id); typ != "weekly" || target != 5 || eff != "2026-11-29" {
		t.Fatalf("pending = %s %d %s", typ, target, eff)
	}
}

func TestChangingBackToTheCurrentGoalCancelsThePendingOne(t *testing.T) {
	e := newClubEnv(t)
	e.clock.T = at("2026-11-25", 9, 0)
	id := createdClub(t, e, "weekly", 3)
	ctx := context.Background()
	_, _ = e.uc.ChangeGoal(ctx, 7, id, "daily", 1)
	if _, err := e.uc.ChangeGoal(ctx, 7, id, "weekly", 3); err != nil {
		t.Fatal(err)
	}
	if typ, _, _ := pendingOf(t, e, id); typ != "" {
		t.Fatalf("pending goal should be cleared, got %s", typ)
	}
}

func TestChangeGoalValidatesAndIsOwnerOnly(t *testing.T) {
	e := newClubEnv(t)
	id := createdClub(t, e, "weekly", 3)
	ctx := context.Background()
	_, err := e.uc.ChangeGoal(ctx, 7, id, "weekly", 8)
	wantCode(t, err, "GOAL_INVALID")

	c, _ := e.uc.Get(ctx, 7, id)
	e.clubs.addMember(c.Club.ID, 9)
	_, err = e.uc.ChangeGoal(ctx, 9, id, "daily", 1)
	wantCode(t, err, "CLUB_OWNER_ONLY")
	_, err = e.uc.ChangeGoal(ctx, 10, id, "daily", 1)
	wantCode(t, err, "CLUB_NOT_FOUND")
}

func TestUpdateInfoAppliesImmediatelyAndIsOwnerOnly(t *testing.T) {
	e := newClubEnv(t)
	id := createdClub(t, e, "weekly", 3)
	ctx := context.Background()

	got, err := e.uc.UpdateInfo(ctx, 7, id, usecase.UpdateClubInput{Name: " วิ่งเย็น ", Description: "หลังเลิกงาน", Emoji: "🚴"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Club.Name != "วิ่งเย็น" || got.Club.Emoji != "🚴" || got.Club.Description == nil || *got.Club.Description != "หลังเลิกงาน" {
		t.Fatalf("club = %+v", got.Club)
	}
	_, err = e.uc.UpdateInfo(ctx, 7, id, usecase.UpdateClubInput{Name: "", Emoji: "🚴"})
	wantCode(t, err, "CLUB_NAME_LENGTH")

	c, _ := e.uc.Get(ctx, 7, id)
	e.clubs.addMember(c.Club.ID, 9)
	_, err = e.uc.UpdateInfo(ctx, 9, id, usecase.UpdateClubInput{Name: "x", Emoji: "🌱"})
	wantCode(t, err, "CLUB_OWNER_ONLY")
}
