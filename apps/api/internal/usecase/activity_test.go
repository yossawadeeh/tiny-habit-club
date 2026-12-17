package usecase_test

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"
	"time"

	"go.uber.org/zap"

	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/models"
)

type activityEnv struct {
	ce        *clubEnv
	clubID    string
	clubDBID  uint
	checkIns  *fakeCheckIns
	acts      *fakeActivities
	parts     *streamParts
	checkInUC usecase.CheckInUsecase
	uc        usecase.ActivityUsecase
}

const friendOfFeed = 8

// newActivityEnv: user 7 owns a weekly club made on Wed 25 Nov 2026 (23:30
// Bangkok) and user 8 joined it then.
func newActivityEnv(t *testing.T) *activityEnv {
	t.Helper()
	ce := newClubEnv(t)
	club, err := ce.uc.Create(context.Background(), 7, validClub())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ce.uc.Join(context.Background(), friendOfFeed, club.Club.InviteToken); err != nil {
		t.Fatal(err)
	}
	cfg := testConfig(t)
	e := &activityEnv{ce: ce, clubID: club.Club.PublicID, clubDBID: club.Club.ID, checkIns: newFakeCheckIns(), parts: newStreamParts(ce.clock)}
	e.acts = newFakeActivities(e.checkIns, ce.clubs)
	files := newFakeFiles(e.checkIns)
	st := newFakeStorage()
	e.checkInUC = usecase.NewCheckInUsecase(cfg, ce.clubs, e.checkIns, e.acts, files, st, ce.clock, zap.NewNop(), e.parts.events)
	e.uc = usecase.NewActivityUsecase(ce.clubs, e.acts, newFakeReactions(e.checkIns), st)
	return e
}

func (e *activityEnv) checkIn(t *testing.T, userID uint, in usecase.CreateCheckInInput) *models.CheckIn {
	t.Helper()
	c, _, err := e.checkInUC.Create(context.Background(), userID, e.clubID, in)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// lastEvent is the latest stream event and its data.
func (e *activityEnv) lastEvent(t *testing.T) (models.ClubStreamEvent, map[string]string) {
	t.Helper()
	evs := e.parts.log.all()
	if len(evs) == 0 {
		t.Fatal("no stream event")
	}
	ev := evs[len(evs)-1]
	var data map[string]string
	if err := json.Unmarshal(ev.Payload, &data); err != nil {
		t.Fatal(err)
	}
	return ev, data
}

func (e *activityEnv) leave(userID uint) {
	e.ce.clubs.mu.Lock()
	defer e.ce.clubs.mu.Unlock()
	now := e.ce.clock.Now()
	for _, m := range e.ce.clubs.members {
		if m.ClubID == e.clubDBID && m.UserID == userID && m.LeftAt == nil {
			m.LeftAt = &now
		}
	}
}

func TestCheckInAddsOneActivityAndTellsTheStreamItsIDUS91(t *testing.T) {
	e := newActivityEnv(t)
	c := e.checkIn(t, friendOfFeed, usecase.CreateCheckInInput{Message: "วิ่งแล้ว"})
	if e.acts.count() != 1 {
		t.Fatalf("activities = %d, want 1", e.acts.count())
	}
	a := e.acts.rows[0]
	if a.Type != models.ActivityCheckIn || a.ActorID != friendOfFeed || a.ClubID != e.clubDBID ||
		a.CheckInID == nil || *a.CheckInID != c.ID || !a.CreatedAt.Equal(c.CreatedAt) {
		t.Fatalf("activity = %+v, check-in %+v", a, c)
	}
	ev, data := e.lastEvent(t)
	if ev.Type != models.StreamCheckInCreated || data["activityId"] != strconv.Itoa(int(a.ID)) {
		t.Fatalf("event %s data %v, want checkin.created with activityId %d", ev.Type, data, a.ID)
	}
	// Checking in again the same day returns the same check-in and adds nothing (US-6.1 AC2).
	e.checkIn(t, friendOfFeed, usecase.CreateCheckInInput{})
	if e.acts.count() != 1 {
		t.Fatalf("activities after a repeat = %d, want 1", e.acts.count())
	}
}

func TestEditMessageAddsNoActivityUS61AC14(t *testing.T) {
	e := newActivityEnv(t)
	c := e.checkIn(t, friendOfFeed, usecase.CreateCheckInInput{Message: "วิ่งแล้ว"})
	id := e.acts.rows[0].ID
	if _, err := e.checkInUC.EditMessage(context.Background(), friendOfFeed, e.clubID, c.PublicID, "5 กม. ลมเย็น"); err != nil {
		t.Fatal(err)
	}
	if e.acts.count() != 1 {
		t.Fatalf("activities after edit = %d, want 1", e.acts.count())
	}
	ev, data := e.lastEvent(t)
	if ev.Type != models.StreamCheckInUpdated || data["activityId"] != strconv.Itoa(int(id)) {
		t.Fatalf("event %s data %v, want checkin.updated of activity %d", ev.Type, data, id)
	}
	// The feed shows the latest message, marked edited.
	page, err := e.uc.List(context.Background(), 7, e.clubID, "")
	if err != nil {
		t.Fatal(err)
	}
	got := page.Items[0].Item.CheckIn
	if got == nil || got.Message == nil || *got.Message != "5 กม. ลมเย็น" || got.EditedAt == nil {
		t.Fatalf("check-in in the feed = %+v, want the edited message", got)
	}
}

func TestCancelDeletesTheActivityUS63AC2(t *testing.T) {
	e := newActivityEnv(t)
	c := e.checkIn(t, friendOfFeed, usecase.CreateCheckInInput{})
	id := e.acts.rows[0].ID
	if err := e.checkInUC.Cancel(context.Background(), friendOfFeed, e.clubID, c.PublicID); err != nil {
		t.Fatal(err)
	}
	if e.acts.count() != 0 {
		t.Fatalf("activities after cancel = %d, want 0", e.acts.count())
	}
	ev, data := e.lastEvent(t)
	if ev.Type != models.StreamCheckInDeleted || data["activityId"] != strconv.Itoa(int(id)) {
		t.Fatalf("event %s data %v, want checkin.deleted of activity %d", ev.Type, data, id)
	}
	page, err := e.uc.List(context.Background(), 7, e.clubID, "")
	if err != nil || len(page.Items) != 0 {
		t.Fatalf("feed after cancel = %+v (%v), want empty: a cancel leaves no trace", page, err)
	}
	// A new check-in the same day gets a new item (US-6.3 AC3).
	e.checkIn(t, friendOfFeed, usecase.CreateCheckInInput{})
	if e.acts.count() != 1 || e.acts.rows[0].ID == id {
		t.Fatalf("activities = %+v, want one new item", e.acts.rows)
	}
}

func TestBackdatedCheckInIsMarkedInTheFeedUS62AC3(t *testing.T) {
	e := newActivityEnv(t)
	e.ce.clock.T = time.Date(2026, 11, 26, 3, 0, 0, 0, time.UTC) // Thu 26 Nov, 10:00 Bangkok
	e.checkIn(t, friendOfFeed, usecase.CreateCheckInInput{Date: "2026-11-25"})
	page, err := e.uc.List(context.Background(), 7, e.clubID, "")
	if err != nil {
		t.Fatal(err)
	}
	ci := page.Items[0].Item.CheckIn
	if ci == nil || !ci.IsBackdated || ci.CheckDate.Format("2006-01-02") != "2026-11-25" {
		t.Fatalf("check-in = %+v, want backdated to 2026-11-25", ci)
	}
}

func TestActivityFeedPagesOf30NewestFirstUS91AC2(t *testing.T) {
	e := newActivityEnv(t)
	for i := 0; i < 31; i++ { // one check-in a day for 31 days
		e.ce.clock.T = time.Date(2026, 11, 26+i, 3, 0, 0, 0, time.UTC)
		e.checkIn(t, 7, usecase.CreateCheckInInput{})
	}
	first, err := e.uc.List(context.Background(), friendOfFeed, e.clubID, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Items) != 30 || first.Items[0].Item.Activity.ID != 31 || first.Items[29].Item.Activity.ID != 2 {
		t.Fatalf("first page: %d items from %d to %d, want 30 from 31 down to 2",
			len(first.Items), first.Items[0].Item.Activity.ID, first.Items[len(first.Items)-1].Item.Activity.ID)
	}
	if first.NextBefore != 2 {
		t.Fatalf("nextBefore = %d, want 2", first.NextBefore)
	}
	second, err := e.uc.List(context.Background(), friendOfFeed, e.clubID, "2")
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Items) != 1 || second.Items[0].Item.Activity.ID != 1 || second.NextBefore != 0 {
		t.Fatalf("second page = %d items, nextBefore %d; want only item 1 and no more", len(second.Items), second.NextBefore)
	}
}

func TestActivityFeedOnlyForMembersUS91AC7(t *testing.T) {
	e := newActivityEnv(t)
	e.checkIn(t, 7, usecase.CreateCheckInInput{})
	_, err := e.uc.List(context.Background(), 99, e.clubID, "")
	wantCode(t, err, "CLUB_NOT_FOUND")
	_, err = e.uc.Get(context.Background(), 99, e.clubID, "1")
	wantCode(t, err, "CLUB_NOT_FOUND")
	// Leaving ends access to the feed too (US-5.1 AC3).
	e.leave(friendOfFeed)
	_, err = e.uc.List(context.Background(), friendOfFeed, e.clubID, "")
	wantCode(t, err, "CLUB_NOT_FOUND")
}

func TestActivityFeedCursorMustBeAPositiveInteger(t *testing.T) {
	e := newActivityEnv(t)
	for _, before := range []string{"abc", "0", "-1", "1.5", "99999999999999999999"} {
		_, err := e.uc.List(context.Background(), 7, e.clubID, before)
		wantCode(t, err, "ACTIVITY_CURSOR_INVALID")
	}
}

func TestActorWhoLeftIsShownWithHasLeftUS51AC4(t *testing.T) {
	e := newActivityEnv(t)
	e.acts.avatars[friendOfFeed] = strPtr("avatars/8.jpg")
	e.checkIn(t, friendOfFeed, usecase.CreateCheckInInput{})
	e.ce.clock.T = e.ce.clock.T.Add(time.Minute)
	e.checkIn(t, 7, usecase.CreateCheckInInput{})
	e.leave(friendOfFeed)
	page, err := e.uc.List(context.Background(), 7, e.clubID, "")
	if err != nil {
		t.Fatal(err)
	}
	mine, theirs := page.Items[0], page.Items[1]
	if !mine.IsMe || mine.HasLeft || mine.AvatarURL != nil {
		t.Fatalf("my item = %+v, want isMe, not left, no avatar", mine)
	}
	if theirs.IsMe || !theirs.HasLeft || theirs.Item.Actor.DisplayName != "name8" ||
		theirs.AvatarURL == nil || *theirs.AvatarURL == "" {
		t.Fatalf("their item = %+v, want hasLeft with their current name and picture", theirs)
	}
}

func TestNewMemberSeesActivityFromBeforeTheyJoinedE13(t *testing.T) {
	e := newActivityEnv(t)
	e.checkIn(t, friendOfFeed, usecase.CreateCheckInInput{})
	e.ce.clock.T = e.ce.clock.T.Add(48 * time.Hour)
	club, err := e.ce.uc.Get(context.Background(), 7, e.clubID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.ce.uc.Join(context.Background(), 9, club.Club.InviteToken); err != nil {
		t.Fatal(err)
	}
	page, err := e.uc.List(context.Background(), 9, e.clubID, "")
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("new member's feed = %+v (%v), want the earlier check-in", page, err)
	}
}

func TestGetActivityReturnsItAsItIsNow(t *testing.T) {
	e := newActivityEnv(t)
	c := e.checkIn(t, friendOfFeed, usecase.CreateCheckInInput{Message: "ก่อน"})
	id := strconv.Itoa(int(e.acts.rows[0].ID))
	if _, err := e.checkInUC.EditMessage(context.Background(), friendOfFeed, e.clubID, c.PublicID, "หลัง"); err != nil {
		t.Fatal(err)
	}
	v, err := e.uc.Get(context.Background(), 7, e.clubID, id)
	if err != nil {
		t.Fatal(err)
	}
	if v.Item.CheckIn == nil || *v.Item.CheckIn.Message != "หลัง" || v.IsMe {
		t.Fatalf("item = %+v, want the edited message", v.Item.CheckIn)
	}
	for _, bad := range []string{"999", "abc", ""} {
		_, err := e.uc.Get(context.Background(), 7, e.clubID, bad)
		wantCode(t, err, "ACTIVITY_NOT_FOUND")
	}
	// Cancelled: gone.
	if err := e.checkInUC.Cancel(context.Background(), friendOfFeed, e.clubID, c.PublicID); err != nil {
		t.Fatal(err)
	}
	_, err = e.uc.Get(context.Background(), 7, e.clubID, id)
	wantCode(t, err, "ACTIVITY_NOT_FOUND")
}
