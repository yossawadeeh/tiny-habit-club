package usecase_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/shared/utils"
)

type checkInEnv struct {
	uc       usecase.CheckInUsecase
	fileUC   usecase.FileUsecase
	clubUC   usecase.ClubUsecase
	clubs    *fakeClubs
	checkIns *fakeCheckIns
	files    *fakeFiles
	storage  *fakeStorage
	clock    *utils.FixedClock
	clubID   string
	ownerID  uint
}

// newCheckInEnv: user 7 owns a weekly club created on Wed 25 Nov 2026; the
// clock is 23:30 that day in Bangkok (16:30 UTC).
func newCheckInEnv(t *testing.T) *checkInEnv {
	t.Helper()
	ce := newClubEnv(t)
	club, err := ce.uc.Create(context.Background(), 7, validClub())
	if err != nil {
		t.Fatal(err)
	}
	cfg := testConfig(t)
	e := &checkInEnv{clubUC: ce.uc, clubs: ce.clubs, checkIns: newFakeCheckIns(), storage: newFakeStorage(), clock: ce.clock, clubID: club.Club.PublicID, ownerID: 7}
	e.files = newFakeFiles(e.checkIns)
	e.uc = usecase.NewCheckInUsecase(cfg, e.clubs, e.checkIns, e.files, e.storage, e.clock, zap.NewNop())
	e.fileUC = usecase.NewFileUsecase(cfg, e.files, newFakeRateLimits(), e.storage, e.clock, zap.NewNop())
	return e
}

func (e *checkInEnv) checkIn(t *testing.T, in usecase.CreateCheckInInput) string {
	t.Helper()
	c, _, err := e.uc.Create(context.Background(), e.ownerID, e.clubID, in)
	if err != nil {
		t.Fatal(err)
	}
	return c.PublicID
}

func TestCheckInUsesTheServerDate(t *testing.T) {
	e := newCheckInEnv(t)
	c, created, err := e.uc.Create(context.Background(), 7, e.clubID, usecase.CreateCheckInInput{})
	if err != nil {
		t.Fatal(err)
	}
	if !created || c.CheckDate.Format("2006-01-02") != "2026-11-25" || c.IsBackdated {
		t.Fatalf("created=%v date=%s backdated=%v, want true 2026-11-25 false", created, c.CheckDate.Format("2006-01-02"), c.IsBackdated)
	}
	if len(c.PublicID) != 26 || c.Message != nil {
		t.Fatalf("public id %q message %v", c.PublicID, c.Message)
	}
}

func TestCheckInJustBeforeAndAfterMidnightAreDifferentDaysE3(t *testing.T) {
	e := newCheckInEnv(t)
	e.clock.T = time.Date(2026, 11, 25, 16, 59, 59, 0, time.UTC) // 23:59:59 Bangkok
	first, _, err := e.uc.Create(context.Background(), 7, e.clubID, usecase.CreateCheckInInput{})
	if err != nil {
		t.Fatal(err)
	}
	e.clock.T = time.Date(2026, 11, 25, 17, 0, 0, 0, time.UTC) // 00:00:00 on the 26th
	second, created, err := e.uc.Create(context.Background(), 7, e.clubID, usecase.CreateCheckInInput{})
	if err != nil {
		t.Fatal(err)
	}
	if !created || first.CheckDate.Format("2006-01-02") != "2026-11-25" || second.CheckDate.Format("2006-01-02") != "2026-11-26" {
		t.Fatalf("got %s and %s (created=%v)", first.CheckDate.Format("2006-01-02"), second.CheckDate.Format("2006-01-02"), created)
	}
}

func TestCheckInTwiceReturnsTheSameCheckIn(t *testing.T) {
	e := newCheckInEnv(t)
	first := e.checkIn(t, usecase.CreateCheckInInput{Message: "วิ่งแล้ว"})
	again, created, err := e.uc.Create(context.Background(), 7, e.clubID, usecase.CreateCheckInInput{Message: "อีกรอบ"})
	if err != nil {
		t.Fatal(err)
	}
	if created || again.PublicID != first || again.Message == nil || *again.Message != "วิ่งแล้ว" {
		t.Fatalf("created=%v id=%s message=%v, want the first check-in unchanged", created, again.PublicID, again.Message)
	}
	if e.checkIns.count() != 1 {
		t.Fatalf("rows = %d, want 1", e.checkIns.count())
	}
}

func TestCheckInOnlyForMembers(t *testing.T) {
	e := newCheckInEnv(t)
	_, _, err := e.uc.Create(context.Background(), 99, e.clubID, usecase.CreateCheckInInput{})
	wantCode(t, err, "CLUB_NOT_FOUND")
	_, err = e.uc.Today(context.Background(), 99, e.clubID)
	wantCode(t, err, "CLUB_NOT_FOUND")
}

func TestCheckInDate(t *testing.T) {
	cases := []struct {
		date string
		code string
	}{
		{"2026-11-25", ""},                     // today, as sent by the sheet
		{"2026-11-24", "CHECKIN_DATE_INVALID"}, // yesterday arrives with issue 014
		{"2026-11-26", "CHECKIN_DATE_INVALID"},
		{"25/11/2026", "CHECKIN_DATE_INVALID"},
	}
	for _, c := range cases {
		t.Run(c.date, func(t *testing.T) {
			e := newCheckInEnv(t)
			_, _, err := e.uc.Create(context.Background(), 7, e.clubID, usecase.CreateCheckInInput{Date: c.date})
			if c.code == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			wantCode(t, err, c.code)
		})
	}
}

func TestCheckInMessageLength(t *testing.T) {
	e := newCheckInEnv(t)
	tooLong := strings.Repeat("🔥", 501)
	_, _, err := e.uc.Create(context.Background(), 7, e.clubID, usecase.CreateCheckInInput{Message: tooLong})
	wantCode(t, err, "CHECKIN_MESSAGE_LENGTH")

	c, _, err := e.uc.Create(context.Background(), 7, e.clubID, usecase.CreateCheckInInput{Message: "  " + strings.Repeat("🔥", 500) + "  "})
	if err != nil {
		t.Fatal(err)
	}
	if c.Message == nil || utils.CharCount(*c.Message) != 500 {
		t.Fatalf("message not kept at 500 emoji (trimmed)")
	}
}

func TestCheckInBlankMessageIsNone(t *testing.T) {
	e := newCheckInEnv(t)
	c, _, err := e.uc.Create(context.Background(), 7, e.clubID, usecase.CreateCheckInInput{Message: "   "})
	if err != nil {
		t.Fatal(err)
	}
	if c.Message != nil {
		t.Fatalf("message = %q, want nil", *c.Message)
	}
}

func TestTodayReturnsServerDateAndMyCheckIn(t *testing.T) {
	e := newCheckInEnv(t)
	got, err := e.uc.Today(context.Background(), 7, e.clubID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Today.Format("2006-01-02") != "2026-11-25" || got.CheckIn != nil {
		t.Fatalf("today=%s checkIn=%v", got.Today.Format("2006-01-02"), got.CheckIn)
	}
	id := e.checkIn(t, usecase.CreateCheckInInput{})
	got, _ = e.uc.Today(context.Background(), 7, e.clubID)
	if got.CheckIn == nil || got.CheckIn.PublicID != id {
		t.Fatalf("checkIn = %v, want %s", got.CheckIn, id)
	}
}

func TestEditMessage(t *testing.T) {
	e := newCheckInEnv(t)
	id := e.checkIn(t, usecase.CreateCheckInInput{})

	e.clock.Advance(5 * time.Minute)
	c, err := e.uc.EditMessage(context.Background(), 7, e.clubID, id, "  5 กม. เหนื่อยมาก 😂 ")
	if err != nil {
		t.Fatal(err)
	}
	if c.Message == nil || *c.Message != "5 กม. เหนื่อยมาก 😂" || c.EditedAt == nil || !c.EditedAt.Equal(e.clock.T) {
		t.Fatalf("message=%v editedAt=%v", c.Message, c.EditedAt)
	}

	c, err = e.uc.EditMessage(context.Background(), 7, e.clubID, id, "")
	if err != nil {
		t.Fatal(err)
	}
	if c.Message != nil {
		t.Fatalf("message = %q, want removed", *c.Message)
	}

	_, err = e.uc.EditMessage(context.Background(), 7, e.clubID, id, strings.Repeat("ก", 501))
	wantCode(t, err, "CHECKIN_MESSAGE_LENGTH")
}

func TestEditMessageUnchangedIsNotMarkedEdited(t *testing.T) {
	e := newCheckInEnv(t)
	id := e.checkIn(t, usecase.CreateCheckInInput{Message: "วิ่งแล้ว"})
	c, err := e.uc.EditMessage(context.Background(), 7, e.clubID, id, "วิ่งแล้ว")
	if err != nil {
		t.Fatal(err)
	}
	if c.EditedAt != nil {
		t.Fatalf("editedAt = %v, want nil when nothing changed", c.EditedAt)
	}
}

func TestOnlyTheAuthorCanEditOrCancel(t *testing.T) {
	e := newCheckInEnv(t)
	id := e.checkIn(t, usecase.CreateCheckInInput{})
	e.clubs.addMember(1, 8)

	_, err := e.uc.EditMessage(context.Background(), 8, e.clubID, id, "แก้ของคนอื่น")
	wantCode(t, err, "CHECKIN_NOT_FOUND")
	wantCode(t, e.uc.Cancel(context.Background(), 8, e.clubID, id), "CHECKIN_NOT_FOUND")
	wantCode(t, e.uc.Cancel(context.Background(), 7, e.clubID, "01UNKNOWN0000000000000000"), "CHECKIN_NOT_FOUND")
	if e.checkIns.count() != 1 {
		t.Fatalf("rows = %d, want 1", e.checkIns.count())
	}
}

func TestCancelTodayThenCheckInAgain(t *testing.T) {
	e := newCheckInEnv(t)
	id := e.checkIn(t, usecase.CreateCheckInInput{Message: "กดผิด"})
	if err := e.uc.Cancel(context.Background(), 7, e.clubID, id); err != nil {
		t.Fatal(err)
	}
	if e.checkIns.count() != 0 {
		t.Fatalf("rows = %d, want 0 (deleted for good)", e.checkIns.count())
	}
	again, created, err := e.uc.Create(context.Background(), 7, e.clubID, usecase.CreateCheckInInput{})
	if err != nil || !created || again.PublicID == id || again.Message != nil {
		t.Fatalf("check in again: created=%v id=%s err=%v", created, again.PublicID, err)
	}
}

func TestCancelYesterdaysCheckInIsClosedForNow(t *testing.T) {
	e := newCheckInEnv(t)
	id := e.checkIn(t, usecase.CreateCheckInInput{})
	e.clock.Advance(24 * time.Hour)
	wantCode(t, e.uc.Cancel(context.Background(), 7, e.clubID, id), "CHECKIN_CANCEL_CLOSED")
}

func testConfig(t *testing.T) *config.Config {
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
	return cfg
}
