package usecase_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"go.uber.org/zap"

	"tiny-habit-club/api/internal/usecase"
	apperror "tiny-habit-club/api/shared/error"
	"tiny-habit-club/api/shared/utils"
)

const friendID uint = 9

type membershipEnv struct {
	*checkInEnv
	members usecase.MembershipUsecase
	repo    *fakeMembership
	token   string
}

// newMembershipEnv: user 7 owns the weekly (3×) club from newCheckInEnv and
// user 9 has joined it. The clock is Wed 25 Nov 2026, 23:30 Bangkok.
func newMembershipEnv(t *testing.T) *membershipEnv {
	t.Helper()
	ce := newCheckInEnv(t)
	e := &membershipEnv{checkInEnv: ce}
	e.repo = &fakeMembership{fakeClubs: ce.clubs, checkIns: ce.checkIns, files: ce.files}
	parts := newStreamParts(ce.clock)
	e.members = usecase.NewMembershipUsecase(testConfig(t), ce.clubs, e.repo, ce.storage, ce.clock, zap.NewNop(), parts.events, parts.access)
	c, err := e.clubUC.Get(context.Background(), e.ownerID, e.clubID)
	if err != nil {
		t.Fatal(err)
	}
	e.token = c.Club.InviteToken
	if _, err := e.clubUC.Join(context.Background(), friendID, e.token); err != nil {
		t.Fatal(err)
	}
	return e
}

func wantAppError(t *testing.T, err error, want *apperror.AppError) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("err = %v, want %s", err, want.Code)
	}
}

func TestMemberLeavesAndTheClubIsGoneForThemUS51(t *testing.T) {
	e := newMembershipEnv(t)
	ctx := context.Background()
	if err := e.members.Leave(ctx, friendID, e.clubID); err != nil {
		t.Fatal(err)
	}
	if mine, _ := e.clubUC.ListMine(ctx, friendID); len(mine) != 0 {
		t.Fatalf("club still listed for the member who left: %+v", mine)
	}
	_, err := e.clubUC.Get(ctx, friendID, e.clubID)
	wantAppError(t, err, usecase.ErrClubNotFound)

	rows := e.clubs.memberRows(1, friendID)
	if len(rows) != 1 || rows[0].LeftAt == nil || !rows[0].LeftAt.Equal(e.clock.Now()) {
		t.Fatalf("membership row = %+v, want left_at set to the server clock (BR-M6: not deleted)", rows)
	}
	owner, err := e.clubUC.Get(ctx, e.ownerID, e.clubID)
	if err != nil || owner.MemberCount != 1 {
		t.Fatalf("owner sees %d members (%v), want 1", owner.MemberCount, err)
	}
}

func TestOwnerCannotLeaveBRM4(t *testing.T) {
	e := newMembershipEnv(t)
	ctx := context.Background()
	err := e.members.Leave(ctx, e.ownerID, e.clubID)
	wantAppError(t, err, usecase.ErrClubOwnerCannotLeave)
	if ae, _ := apperror.As(err); ae.HTTPStatus != http.StatusForbidden {
		t.Fatalf("status %d, want 403", ae.HTTPStatus)
	}
	if _, err := e.clubUC.Get(ctx, e.ownerID, e.clubID); err != nil {
		t.Fatalf("owner lost access: %v", err)
	}
}

func TestLeavingTwiceOrWithoutMembershipIsNotFound(t *testing.T) {
	e := newMembershipEnv(t)
	ctx := context.Background()
	if err := e.members.Leave(ctx, friendID, e.clubID); err != nil {
		t.Fatal(err)
	}
	wantAppError(t, e.members.Leave(ctx, friendID, e.clubID), usecase.ErrClubNotFound)
	wantAppError(t, e.members.Leave(ctx, 11, e.clubID), usecase.ErrClubNotFound)
	wantAppError(t, e.members.Leave(ctx, friendID, "no-such-club"), usecase.ErrClubNotFound)
}

func TestAfterLeavingEveryCheckInActionIsNotFoundUS51AC3E20(t *testing.T) {
	e := newMembershipEnv(t)
	ctx := context.Background()
	mine, _, err := e.uc.Create(ctx, friendID, e.clubID, usecase.CreateCheckInInput{Message: "วิ่งแล้ว"})
	if err != nil {
		t.Fatal(err)
	}
	ownersWithPhoto := e.checkIn(t, usecase.CreateCheckInInput{FileID: e.upload(t, e.ownerID)})
	if _, err := e.uc.PhotoURL(ctx, friendID, e.clubID, ownersWithPhoto); err != nil {
		t.Fatalf("a member opens the photo: %v", err)
	}

	if err := e.members.Leave(ctx, friendID, e.clubID); err != nil {
		t.Fatal(err)
	}

	_, err = e.uc.Today(ctx, friendID, e.clubID)
	wantAppError(t, err, usecase.ErrClubNotFound)
	_, _, err = e.uc.Create(ctx, friendID, e.clubID, usecase.CreateCheckInInput{})
	wantAppError(t, err, usecase.ErrClubNotFound)
	_, err = e.uc.EditMessage(ctx, friendID, e.clubID, mine.PublicID, "แก้")
	wantAppError(t, err, usecase.ErrClubNotFound)
	wantAppError(t, e.uc.Cancel(ctx, friendID, e.clubID, mine.PublicID), usecase.ErrClubNotFound)
	_, err = e.uc.PhotoURL(ctx, friendID, e.clubID, ownersWithPhoto)
	wantAppError(t, err, usecase.ErrClubNotFound)
}

func TestLeavingKeepsTheCheckInsBRM6(t *testing.T) {
	e := newMembershipEnv(t)
	ctx := context.Background()
	if _, _, err := e.uc.Create(ctx, friendID, e.clubID, usecase.CreateCheckInInput{Message: "วิ่งแล้ว"}); err != nil {
		t.Fatal(err)
	}
	if err := e.members.Leave(ctx, friendID, e.clubID); err != nil {
		t.Fatal(err)
	}
	if n := e.checkIns.count(); n != 1 {
		t.Fatalf("%d check-ins after leaving, want 1 (BR-M6)", n)
	}
}

// E13 / US-5.4: history stays, the streak starts over from the new join, the
// first period after it is prorated (BR-G5) and the days before it can't be
// backdated (US-6.2 AC2).
func TestRejoiningKeepsHistoryAndStartsOverE13(t *testing.T) {
	ctx := context.Background()
	ce := newClubEnv(t)
	cfg := testConfig(t)
	bkk := cfg.Location
	at := func(day int) time.Time { return time.Date(2026, 11, day, 10, 0, 0, 0, bkk) }
	ce.clock.T = at(1) // Sun 1 Nov 2026: the club starts with 3 times a week
	club, err := ce.uc.Create(ctx, 7, validClub())
	if err != nil {
		t.Fatal(err)
	}
	e := &checkInEnv{clubUC: ce.uc, clubs: ce.clubs, checkIns: newFakeCheckIns(), storage: newFakeStorage(), clock: ce.clock, clubID: club.Club.PublicID, ownerID: 7}
	e.files = newFakeFiles(e.checkIns)
	e.uc = usecase.NewCheckInUsecase(cfg, e.clubs, e.checkIns, newFakeActivities(e.checkIns, e.clubs), e.files, e.storage, e.clock, zap.NewNop(), noStream(e.clock))
	parts := newStreamParts(ce.clock)
	members := usecase.NewMembershipUsecase(cfg, ce.clubs, &fakeMembership{fakeClubs: ce.clubs, checkIns: e.checkIns, files: e.files}, e.storage, ce.clock, zap.NewNop(), parts.events, parts.access)

	if _, err := ce.uc.Join(ctx, friendID, club.Club.InviteToken); err != nil {
		t.Fatal(err)
	}
	for _, day := range []int{1, 2, 3, 8, 9, 10, 15, 16, 17} { // three weeks reached
		e.clock.T = at(day)
		if _, _, err := e.uc.Create(ctx, friendID, e.clubID, usecase.CreateCheckInInput{}); err != nil {
			t.Fatal(err)
		}
	}
	e.clock.T = at(19)
	if err := members.Leave(ctx, friendID, e.clubID); err != nil {
		t.Fatal(err)
	}
	e.clock.T = at(25) // Wed 25 Nov: back with the same link
	back, err := ce.uc.Join(ctx, friendID, club.Club.InviteToken)
	if err != nil {
		t.Fatalf("rejoin with the invite link (US-5.4 AC1): %v", err)
	}
	if !back.JoinedAt.Equal(at(25)) {
		t.Fatalf("joinedAt = %v, want the new join %v", back.JoinedAt, at(25))
	}
	if rows := ce.clubs.memberRows(1, friendID); len(rows) != 2 || rows[0].LeftAt == nil || rows[1].LeftAt != nil {
		t.Fatalf("membership rows = %+v, want the old row kept with left_at and a new active row", rows)
	}

	var days []time.Time
	for _, c := range e.checkIns.rows {
		if c.UserID == friendID {
			days = append(days, c.CheckDate)
		}
	}
	if len(days) != 9 {
		t.Fatalf("%d old check-ins, want all 9 kept (US-5.4 AC2)", len(days))
	}
	p := utils.ComputeProgress(utils.ProgressInput{
		Goals:       []utils.GoalChange{{GoalType: back.Goal.GoalType, Target: back.Goal.Target, EffectiveFrom: back.Goal.EffectiveFrom}},
		MemberSince: back.JoinedAt, CheckIns: days, Today: utils.Today(e.clock, bkk), Location: bkk,
	})
	if p.Streak.Current != 0 {
		t.Fatalf("streak = %d, want 0 after rejoining (E13)", p.Streak.Current)
	}
	if p.Current == nil || !p.Current.Partial || p.Current.Target != 2 {
		t.Fatalf("first period = %+v, want partial Wed–Sat with target ceil(3×4/7) = 2 (BR-G5)", p.Current)
	}

	today, err := e.uc.Today(ctx, friendID, e.clubID)
	if err != nil || today.CanBackdate {
		t.Fatalf("canBackdate = %v (%v), want false: yesterday is before the rejoin", today.CanBackdate, err)
	}
	_, _, err = e.uc.Create(ctx, friendID, e.clubID, usecase.CreateCheckInInput{Date: "2026-11-24"})
	wantAppError(t, err, usecase.ErrCheckInBackdateEarly)
}
