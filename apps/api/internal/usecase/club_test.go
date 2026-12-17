package usecase_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/shared/utils"
)

type clubEnv struct {
	uc    usecase.ClubUsecase
	clubs *fakeClubs
	clock *utils.FixedClock
	// parts and acts take the stream events and feed items of club changes
	// made through uc (task 022).
	parts *streamParts
	acts  *fakeActivities
}

func newClubEnv(t *testing.T) *clubEnv {
	t.Helper()
	cfg, err := config.FromEnv(func(k string) string {
		if k == "APP_ENV" {
			return "test"
		}
		return ""
	})
	if err != nil {
		t.Fatal(err)
	}
	// Wed 25 Nov 2026, 23:30 Bangkok (16:30 UTC)
	e := &clubEnv{clubs: newFakeClubs(), clock: &utils.FixedClock{T: time.Date(2026, 11, 25, 16, 30, 0, 0, time.UTC)}}
	e.parts = newStreamParts(e.clock)
	e.acts = newFakeActivities(newFakeCheckIns(), e.clubs)
	e.uc = usecase.NewClubUsecase(cfg, e.clubs, newFakeRateLimits(), e.clock, e.parts.events, e.acts)
	return e
}

func validClub() usecase.CreateClubInput {
	return usecase.CreateClubInput{Name: "วิ่งเช้า 3 กม.", Emoji: "🏃", GoalType: "weekly", GoalTarget: 3}
}

func TestCreateClubMakesTheCreatorOwnerAndFirstMember(t *testing.T) {
	e := newClubEnv(t)
	c, err := e.uc.Create(context.Background(), 7, validClub())
	if err != nil {
		t.Fatal(err)
	}
	if c.Role != "owner" || c.MemberCount != 1 || c.Club.OwnerID != 7 {
		t.Fatalf("got role=%s members=%d owner=%d", c.Role, c.MemberCount, c.Club.OwnerID)
	}
	if c.Goal.GoalType != "weekly" || c.Goal.Target != 3 {
		t.Fatalf("goal = %+v", c.Goal)
	}
	if len(c.Club.PublicID) != 26 {
		t.Fatalf("public id %q", c.Club.PublicID)
	}
}

func TestClubStartsOnTodayInServerTimezone(t *testing.T) {
	e := newClubEnv(t) // 16:30 UTC on 25 Nov = 23:30 on 25 Nov in Bangkok
	c, err := e.uc.Create(context.Background(), 7, validClub())
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Club.StartDate.Format("2006-01-02"); got != "2026-11-25" {
		t.Fatalf("start date %s, want 2026-11-25 (US-3.1 AC6)", got)
	}
	if got := c.Goal.EffectiveFrom.Format("2006-01-02"); got != "2026-11-25" {
		t.Fatalf("goal effective from %s", got)
	}
	e.clock.Advance(31 * time.Minute) // 00:01 on 26 Nov in Bangkok
	c2, _ := e.uc.Create(context.Background(), 7, validClub())
	if got := c2.Club.StartDate.Format("2006-01-02"); got != "2026-11-26" {
		t.Fatalf("after midnight Bangkok: %s, want 2026-11-26", got)
	}
}

func TestCreateClubDefaultsAndTrimming(t *testing.T) {
	e := newClubEnv(t)
	in := validClub()
	in.Name, in.Description, in.Emoji = "  อ่านหนังสือ  ", "   ", ""
	c, err := e.uc.Create(context.Background(), 7, in)
	if err != nil {
		t.Fatal(err)
	}
	if c.Club.Name != "อ่านหนังสือ" || c.Club.Description != nil || c.Club.Emoji != "🌱" {
		t.Fatalf("got name=%q desc=%v emoji=%q", c.Club.Name, c.Club.Description, c.Club.Emoji)
	}
}

func TestCreateClubValidation(t *testing.T) {
	cases := []struct {
		name string
		edit func(*usecase.CreateClubInput)
		code string
	}{
		{"empty name", func(i *usecase.CreateClubInput) { i.Name = "   " }, "CLUB_NAME_LENGTH"},
		{"name 51 chars", func(i *usecase.CreateClubInput) { i.Name = strings.Repeat("ก", 51) }, "CLUB_NAME_LENGTH"},
		{"description 301", func(i *usecase.CreateClubInput) { i.Description = strings.Repeat("ก", 301) }, "CLUB_DESCRIPTION_LENGTH"},
		{"emoji not in set", func(i *usecase.CreateClubInput) { i.Emoji = "🦄" }, "CLUB_EMOJI_INVALID"},
		{"unknown goal type", func(i *usecase.CreateClubInput) { i.GoalType = "yearly" }, "GOAL_INVALID"},
		{"weekly 0", func(i *usecase.CreateClubInput) { i.GoalTarget = 0 }, "GOAL_INVALID"},
		{"weekly 8", func(i *usecase.CreateClubInput) { i.GoalTarget = 8 }, "GOAL_INVALID"},
		{"monthly 0", func(i *usecase.CreateClubInput) { i.GoalType, i.GoalTarget = "monthly", 0 }, "GOAL_INVALID"},
		{"monthly 29", func(i *usecase.CreateClubInput) { i.GoalType, i.GoalTarget = "monthly", 29 }, "GOAL_INVALID"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newClubEnv(t)
			in := validClub()
			c.edit(&in)
			_, err := e.uc.Create(context.Background(), 7, in)
			wantCode(t, err, c.code)
		})
	}
}

func TestCreateClubAcceptsBoundaryValues(t *testing.T) {
	ok := []func(*usecase.CreateClubInput){
		func(i *usecase.CreateClubInput) { i.Name = "ก" },
		func(i *usecase.CreateClubInput) { i.Name = strings.Repeat("ก", 50) },
		func(i *usecase.CreateClubInput) { i.Description = strings.Repeat("ก", 300) },
		func(i *usecase.CreateClubInput) { i.GoalTarget = 1 },
		func(i *usecase.CreateClubInput) { i.GoalTarget = 7 },
		func(i *usecase.CreateClubInput) { i.GoalType, i.GoalTarget = "monthly", 1 },
		func(i *usecase.CreateClubInput) { i.GoalType, i.GoalTarget = "monthly", 28 },
	}
	for idx, edit := range ok {
		e := newClubEnv(t)
		in := validClub()
		edit(&in)
		if _, err := e.uc.Create(context.Background(), 7, in); err != nil {
			t.Fatalf("case %d: %v", idx, err)
		}
	}
}

func TestDailyGoalIsAlwaysOncePerDay(t *testing.T) {
	e := newClubEnv(t)
	in := validClub()
	in.GoalType, in.GoalTarget = "daily", 5
	c, err := e.uc.Create(context.Background(), 7, in)
	if err != nil {
		t.Fatal(err)
	}
	if c.Goal.Target != 1 {
		t.Fatalf("daily target = %d, want 1 (BR-G1)", c.Goal.Target)
	}
}

func TestCannotBeInMoreThanTwentyClubs(t *testing.T) {
	e := newClubEnv(t)
	ctx := context.Background()
	for i := 0; i < 20; i++ {
		if _, err := e.uc.Create(ctx, 7, validClub()); err != nil {
			t.Fatalf("club %d: %v", i+1, err)
		}
		if (i+1)%10 == 0 {
			e.clock.Advance(24 * time.Hour) // stay under the 10-per-day limit
		}
	}
	_, err := e.uc.Create(ctx, 7, validClub())
	wantCode(t, err, "CLUB_LIMIT")
}

func TestCanCreateTenClubsPerDay(t *testing.T) {
	e := newClubEnv(t)
	ctx := context.Background()
	e.clock.T = time.Date(2026, 11, 25, 3, 0, 0, 0, time.UTC) // 10:00 Bangkok
	for i := 0; i < 10; i++ {
		if _, err := e.uc.Create(ctx, 7, validClub()); err != nil {
			t.Fatalf("club %d: %v", i+1, err)
		}
	}
	_, err := e.uc.Create(ctx, 7, validClub())
	wantCode(t, err, "CLUB_CREATE_LIMIT")

	e.clock.T = time.Date(2026, 11, 25, 17, 0, 0, 0, time.UTC) // 00:00 next day in Bangkok
	if _, err := e.uc.Create(ctx, 7, validClub()); err != nil {
		t.Fatalf("new day in Bangkok: %v", err)
	}
}

func TestListAndGetOnlyShowMyClubs(t *testing.T) {
	e := newClubEnv(t)
	ctx := context.Background()
	mine, _ := e.uc.Create(ctx, 7, validClub())
	other, _ := e.uc.Create(ctx, 8, validClub())

	list, err := e.uc.ListMine(ctx, 7)
	if err != nil || len(list) != 1 || list[0].Club.PublicID != mine.Club.PublicID {
		t.Fatalf("list = %+v %v", list, err)
	}
	if _, err := e.uc.Get(ctx, 7, mine.Club.PublicID); err != nil {
		t.Fatal(err)
	}
	_, err = e.uc.Get(ctx, 7, other.Club.PublicID)
	wantCode(t, err, "CLUB_NOT_FOUND")
}
