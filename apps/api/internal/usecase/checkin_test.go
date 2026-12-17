package usecase_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/models/composeModel"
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
	// parts and acts are where club and membership changes of the env write.
	parts *streamParts
	acts  *fakeActivities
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
	e := &checkInEnv{clubUC: ce.uc, clubs: ce.clubs, checkIns: newFakeCheckIns(), storage: newFakeStorage(), clock: ce.clock, clubID: club.Club.PublicID, ownerID: 7, parts: ce.parts, acts: ce.acts}
	e.files = newFakeFiles(e.checkIns)
	e.uc = usecase.NewCheckInUsecase(cfg, e.clubs, e.checkIns, newFakeActivities(e.checkIns, e.clubs), e.files, e.storage, e.clock, zap.NewNop(), noStream(e.clock))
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
		{"2026-11-25", ""},                           // today, as sent by the sheet
		{"2026-11-24", "CHECKIN_BACKDATE_TOO_EARLY"}, // yesterday, but before the club started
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

// BR-C4 [C #32]: any check-in dated yesterday, normal or backdated, can be
// cancelled until the end of today; two days back it is closed.
func TestCancelYesterdaysCheckInUntilTheEndOfToday(t *testing.T) {
	e := newCheckInEnv(t)
	normal := e.checkIn(t, usecase.CreateCheckInInput{})         // Wed 25
	e.clock.T = time.Date(2026, 11, 26, 16, 59, 59, 0, time.UTC) // Thu 26 23:59:59
	if err := e.uc.Cancel(context.Background(), 7, e.clubID, normal); err != nil {
		t.Fatalf("cancel yesterday's normal check-in: %v", err)
	}

	backdated := e.checkIn(t, usecase.CreateCheckInInput{Date: "2026-11-25"})
	if err := e.uc.Cancel(context.Background(), 7, e.clubID, backdated); err != nil {
		t.Fatalf("cancel yesterday's backdated check-in: %v", err)
	}

	old := e.checkIn(t, usecase.CreateCheckInInput{Date: "2026-11-25"})
	e.clock.T = time.Date(2026, 11, 26, 17, 0, 0, 0, time.UTC) // Fri 27 00:00:00
	wantCode(t, e.uc.Cancel(context.Background(), 7, e.clubID, old), "CHECKIN_CANCEL_CLOSED")
}

// US-6.2 AC1, AC3, BR-C3: yesterday can be checked in until the end of today
// and is marked as backdated.
func TestBackdateYesterday(t *testing.T) {
	e := newCheckInEnv(t)
	e.clock.T = time.Date(2026, 11, 26, 2, 0, 0, 0, time.UTC) // Thu 26 09:00
	c, created, err := e.uc.Create(context.Background(), 7, e.clubID, usecase.CreateCheckInInput{Date: "2026-11-25", Message: "ลืมกด"})
	if err != nil {
		t.Fatal(err)
	}
	if !created || c.CheckDate.Format("2006-01-02") != "2026-11-25" || !c.IsBackdated || c.Message == nil {
		t.Fatalf("created=%v date=%s backdated=%v message=%v", created, c.CheckDate.Format("2006-01-02"), c.IsBackdated, c.Message)
	}
	today := e.checkIn(t, usecase.CreateCheckInInput{})
	if today == c.PublicID {
		t.Fatal("today's check-in must be a separate row")
	}
}

// BR-C1: backdating the same day again returns the first check-in unchanged.
func TestBackdateTwiceReturnsTheSameCheckIn(t *testing.T) {
	e := newCheckInEnv(t)
	e.clock.T = time.Date(2026, 11, 26, 2, 0, 0, 0, time.UTC)
	first := e.checkIn(t, usecase.CreateCheckInInput{Date: "2026-11-25", Message: "ครั้งแรก"})
	again, created, err := e.uc.Create(context.Background(), 7, e.clubID, usecase.CreateCheckInInput{Date: "2026-11-25", Message: "ครั้งสอง"})
	if err != nil {
		t.Fatal(err)
	}
	if created || again.PublicID != first || *again.Message != "ครั้งแรก" {
		t.Fatalf("created=%v id=%s message=%q, want the first one unchanged", created, again.PublicID, *again.Message)
	}
}

// A normal check-in made yesterday stays normal when yesterday is sent again.
func TestBackdateOverANormalCheckInKeepsItNormal(t *testing.T) {
	e := newCheckInEnv(t)
	first := e.checkIn(t, usecase.CreateCheckInInput{})
	e.clock.Advance(time.Hour) // Thu 26 00:30
	again, created, err := e.uc.Create(context.Background(), 7, e.clubID, usecase.CreateCheckInInput{Date: "2026-11-25"})
	if err != nil {
		t.Fatal(err)
	}
	if created || again.PublicID != first || again.IsBackdated {
		t.Fatalf("created=%v id=%s backdated=%v", created, again.PublicID, again.IsBackdated)
	}
}

// US-6.2 AC1 example: on Wednesday Monday is out of reach.
func TestBackdateTwoDaysAgoIsRejected(t *testing.T) {
	e := newCheckInEnv(t)
	e.clock.T = time.Date(2026, 11, 27, 2, 0, 0, 0, time.UTC) // Fri 27
	_, _, err := e.uc.Create(context.Background(), 7, e.clubID, usecase.CreateCheckInInput{Date: "2026-11-25"})
	wantCode(t, err, "CHECKIN_DATE_INVALID")
}

// E3, E19: just after midnight, and a sheet opened before midnight that sends
// the old date, both land on yesterday.
func TestBackdateJustAfterMidnightE3(t *testing.T) {
	e := newCheckInEnv(t)
	e.clock.T = time.Date(2026, 11, 25, 17, 0, 1, 0, time.UTC) // Thu 26 00:00:01
	c, created, err := e.uc.Create(context.Background(), 7, e.clubID, usecase.CreateCheckInInput{Date: "2026-11-25"})
	if err != nil {
		t.Fatal(err)
	}
	// [C #43]: saved after the day ended, so it is backdated even if the sheet was opened before midnight.
	if !created || c.CheckDate.Format("2006-01-02") != "2026-11-25" || !c.IsBackdated {
		t.Fatalf("created=%v date=%s backdated=%v", created, c.CheckDate.Format("2006-01-02"), c.IsBackdated)
	}
}

// US-6.2 AC2: not before the club started, nor before the member's latest join.
func TestBackdateNotBeforeJoining(t *testing.T) {
	e := newCheckInEnv(t)
	e.clock.T = time.Date(2026, 11, 26, 2, 0, 0, 0, time.UTC) // Thu 26 09:00
	e.clubs.addMemberAt(1, 8, e.clock.T)

	_, _, err := e.uc.Create(context.Background(), 8, e.clubID, usecase.CreateCheckInInput{Date: "2026-11-25"})
	wantCode(t, err, "CHECKIN_BACKDATE_TOO_EARLY")

	e.clock.T = time.Date(2026, 11, 27, 2, 0, 0, 0, time.UTC) // Fri 27
	if _, _, err := e.uc.Create(context.Background(), 8, e.clubID, usecase.CreateCheckInInput{Date: "2026-11-26"}); err != nil {
		t.Fatalf("backdate the join day: %v", err)
	}
}

// The join day is a Bangkok day: 00:30 on the 26th is 17:30 UTC on the 25th.
func TestBackdateJoinDayIsTheBangkokDay(t *testing.T) {
	e := newCheckInEnv(t)
	e.clubs.addMemberAt(1, 8, time.Date(2026, 11, 25, 17, 30, 0, 0, time.UTC))
	e.clock.T = time.Date(2026, 11, 26, 2, 0, 0, 0, time.UTC)
	_, _, err := e.uc.Create(context.Background(), 8, e.clubID, usecase.CreateCheckInInput{Date: "2026-11-25"})
	wantCode(t, err, "CHECKIN_BACKDATE_TOO_EARLY")
}

// The club page needs yesterday's state for the backdate bar (PRD 6.2).
func TestTodayTellsWhetherYesterdayCanBeBackdated(t *testing.T) {
	e := newCheckInEnv(t)
	got, err := e.uc.Today(context.Background(), 7, e.clubID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Yesterday.Format("2006-01-02") != "2026-11-24" || got.CanBackdate || got.YesterdayCheckIn != nil {
		t.Fatalf("creation day: yesterday=%s canBackdate=%v checkIn=%v, want 2026-11-24 false nil",
			got.Yesterday.Format("2006-01-02"), got.CanBackdate, got.YesterdayCheckIn)
	}

	e.clock.T = time.Date(2026, 11, 26, 2, 0, 0, 0, time.UTC)
	got, _ = e.uc.Today(context.Background(), 7, e.clubID)
	if !got.CanBackdate || got.YesterdayCheckIn != nil {
		t.Fatalf("next day: canBackdate=%v checkIn=%v, want true nil", got.CanBackdate, got.YesterdayCheckIn)
	}
	id := e.checkIn(t, usecase.CreateCheckInInput{Date: "2026-11-25"})
	got, _ = e.uc.Today(context.Background(), 7, e.clubID)
	if got.YesterdayCheckIn == nil || got.YesterdayCheckIn.PublicID != id || !got.YesterdayCheckIn.IsBackdated {
		t.Fatalf("after backdating: checkIn=%v, want %s backdated", got.YesterdayCheckIn, id)
	}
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

// --- BR-M6: leaving while the change waits for the club's lock (task 052) ---

// leavesAfterCheck runs after once, right after the first membership check
// succeeds: the member leaves while the change waits for the club's lock.
type leavesAfterCheck struct {
	repository.ClubRepository
	after func()
	done  bool
}

func (l *leavesAfterCheck) FindForMember(ctx context.Context, publicID string, userID uint, today time.Time) (*composeModel.ClubSummary, error) {
	s, err := l.ClubRepository.FindForMember(ctx, publicID, userID, today)
	if err == nil && !l.done && l.after != nil {
		l.done = true
		l.after()
	}
	return s, err
}

// leaveClub marks the member as having left, as the leave usecase does.
func (e *checkInEnv) leaveClub(userID uint) {
	e.clubs.mu.Lock()
	defer e.clubs.mu.Unlock()
	now := e.clock.Now()
	for _, m := range e.clubs.members {
		if m.UserID == userID && m.LeftAt == nil {
			m.LeftAt = &now
		}
	}
}

// racing is a check-in usecase over the env's stores whose member leaves
// right after the first membership check, and the stream it writes to.
func (e *checkInEnv) racing(t *testing.T) (usecase.CheckInUsecase, *streamParts) {
	t.Helper()
	parts := newStreamParts(e.clock)
	clubs := &leavesAfterCheck{ClubRepository: e.clubs}
	uc := usecase.NewCheckInUsecase(testConfig(t), clubs, e.checkIns, newFakeActivities(e.checkIns, e.clubs), e.files, e.storage, e.clock, zap.NewNop(), parts.events)
	clubs.after = func() { e.leaveClub(e.ownerID) }
	return uc, parts
}

func TestLeavingWhileTheCheckInWaitsForTheLockWritesNothingBRM6(t *testing.T) {
	e := newCheckInEnv(t)
	uc, parts := e.racing(t)
	_, _, err := uc.Create(context.Background(), e.ownerID, e.clubID, usecase.CreateCheckInInput{Message: "วิ่งแล้ว"})
	wantCode(t, err, "CLUB_NOT_FOUND")
	if e.checkIns.count() != 0 || len(parts.log.all()) != 0 {
		t.Fatalf("rows=%d events=%d, want nothing written", e.checkIns.count(), len(parts.log.all()))
	}
}

func TestLeavingWhileTheEditWaitsForTheLockWritesNothingBRM6(t *testing.T) {
	e := newCheckInEnv(t)
	id := e.checkIn(t, usecase.CreateCheckInInput{Message: "เดิม"})
	uc, parts := e.racing(t)
	_, err := uc.EditMessage(context.Background(), e.ownerID, e.clubID, id, "ใหม่")
	wantCode(t, err, "CLUB_NOT_FOUND")
	if m := e.checkIns.rows[0].Message; m == nil || *m != "เดิม" || len(parts.log.all()) != 0 {
		t.Fatalf("message=%v events=%d, want the old message and no event", m, len(parts.log.all()))
	}
}

func TestLeavingWhileTheCancelWaitsForTheLockWritesNothingBRM6(t *testing.T) {
	e := newCheckInEnv(t)
	id := e.checkIn(t, usecase.CreateCheckInInput{})
	uc, parts := e.racing(t)
	err := uc.Cancel(context.Background(), e.ownerID, e.clubID, id)
	wantCode(t, err, "CLUB_NOT_FOUND")
	if e.checkIns.count() != 1 || len(parts.log.all()) != 0 {
		t.Fatalf("rows=%d events=%d, want the check-in kept and no event", e.checkIns.count(), len(parts.log.all()))
	}
}
