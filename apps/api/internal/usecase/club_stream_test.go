package usecase_test

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"

	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/shared/events"
	"tiny-habit-club/api/shared/utils"
)

type sseLine struct {
	id      int64
	typ     string
	data    string
	comment bool
}

// recWriter hands every written event to the test.
type recWriter struct{ ch chan sseLine }

func newRecWriter() recWriter { return recWriter{ch: make(chan sseLine, 512)} }

func (w recWriter) Event(id int64, typ string, data []byte) error {
	w.ch <- sseLine{id: id, typ: typ, data: string(data)}
	return nil
}

func (w recWriter) Comment(text string) error {
	w.ch <- sseLine{comment: true, data: text}
	return nil
}

func (w recWriter) next(t *testing.T) sseLine {
	t.Helper()
	select {
	case l := <-w.ch:
		return l
	case <-time.After(time.Second):
		t.Fatal("nothing written")
		return sseLine{}
	}
}

func (w recWriter) none(t *testing.T) {
	t.Helper()
	select {
	case l := <-w.ch:
		t.Fatalf("unexpected write %+v", l)
	case <-time.After(30 * time.Millisecond):
	}
}

type fakeSessionChecker struct {
	mu sync.Mutex
	ok map[string]utils.Principal
}

func (f *fakeSessionChecker) Authenticate(_ context.Context, token string) (utils.Principal, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if p, ok := f.ok[token]; ok {
		return p, nil
	}
	return utils.Principal{}, usecase.ErrUnauthenticated
}

func (f *fakeSessionChecker) set(token string, p *utils.Principal) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if p == nil {
		delete(f.ok, token)
		return
	}
	f.ok[token] = *p
}

type streamEnv struct {
	ce       *clubEnv
	parts    *streamParts
	sessions *fakeSessionChecker
	uc       usecase.ClubStreamUsecase
	checkIns usecase.CheckInUsecase
	clubID   string
	clubDBID uint
	tick     chan time.Time
	owner    utils.Principal
}

const friendOfStream = 8

// newStreamEnv: user 7 owns a club that user 8 joined; both have a session.
func newStreamEnv(t *testing.T) *streamEnv {
	t.Helper()
	ce := newClubEnv(t)
	club, err := ce.uc.Create(context.Background(), 7, validClub())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ce.uc.Join(context.Background(), friendOfStream, club.Club.InviteToken); err != nil {
		t.Fatal(err)
	}
	e := &streamEnv{ce: ce, parts: newStreamParts(ce.clock), clubID: club.Club.PublicID, clubDBID: club.Club.ID,
		tick: make(chan time.Time), sessions: &fakeSessionChecker{ok: map[string]utils.Principal{}}}
	e.owner = utils.Principal{UserID: 7, UserPublicID: "u7", SessionID: 70, SessionPublicID: "s7"}
	e.sessions.set("tok7", &e.owner)
	e.sessions.set("tok8", &utils.Principal{UserID: friendOfStream, UserPublicID: "u8", SessionID: 80, SessionPublicID: "s8"})
	cfg := testConfig(t)
	e.uc = usecase.NewClubStreamUsecase(cfg, ce.clubs, e.parts.log, e.parts.hub, e.sessions, ce.clock, zap.NewNop())
	usecase.SetStreamTicker(e.uc, func(time.Duration) (<-chan time.Time, func()) { return e.tick, func() {} })
	streamCheckIns := newFakeCheckIns()
	e.checkIns = usecase.NewCheckInUsecase(cfg, ce.clubs, streamCheckIns, newFakeActivities(streamCheckIns, ce.clubs), newFakeFiles(streamCheckIns), newFakeStorage(), ce.clock, zap.NewNop(), e.parts.events)
	return e
}

// open opens the owner's stream and runs it; done receives Run's result.
func (e *streamEnv) open(t *testing.T, lastEventID string) (recWriter, chan error) {
	t.Helper()
	s, err := e.uc.Open(context.Background(), e.owner, "tok7", e.clubID, lastEventID)
	if err != nil {
		t.Fatal(err)
	}
	w := newRecWriter()
	done := make(chan error, 1)
	go func() { done <- s.Run(context.Background(), w) }()
	t.Cleanup(s.Close)
	return w, done
}

// appendN logs n events without publishing them (as if they happened while
// the client was away).
func (e *streamEnv) appendN(t *testing.T, n int) {
	t.Helper()
	for range n {
		if _, err := e.parts.log.Append(context.Background(), e.clubDBID, models.StreamCheckInUpdated, []byte(`{}`), e.ce.clock.Now()); err != nil {
			t.Fatal(err)
		}
	}
}

func wantEvent(t *testing.T, got sseLine, id int64, typ string) {
	t.Helper()
	if got.comment || got.id != id || got.typ != typ {
		t.Fatalf("got %+v, want id %d %s", got, id, typ)
	}
}

func waitEnded(t *testing.T, done chan error) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("stream still running")
	}
}

func TestStreamRefusesOutsidersBeforeAnythingIsWrittenE12(t *testing.T) {
	e := newStreamEnv(t)
	outsider := utils.Principal{UserID: 99, UserPublicID: "u99", SessionPublicID: "s99"}
	for _, club := range []string{e.clubID, "no-such-club"} {
		_, err := e.uc.Open(context.Background(), outsider, "tok99", club, "")
		wantAppError(t, err, usecase.ErrClubNotFound)
	}
	_, err := e.uc.Open(context.Background(), e.owner, "tok7", "no-such-club", "")
	wantAppError(t, err, usecase.ErrClubNotFound)
}

func TestFreshStreamStartsAtTheLatestEventThenGoesLiveUS91AC3(t *testing.T) {
	e := newStreamEnv(t)
	e.appendN(t, 3)
	w, _ := e.open(t, "")
	wantEvent(t, w.next(t), 3, usecase.StreamEventReady)

	// The friend checks in: the owner's stream gets it with the next seq.
	ci, _, err := e.checkIns.Create(context.Background(), friendOfStream, e.clubID, usecase.CreateCheckInInput{})
	if err != nil {
		t.Fatal(err)
	}
	got := w.next(t)
	wantEvent(t, got, 4, models.StreamCheckInCreated)
	var data map[string]string
	if err := json.Unmarshal([]byte(got.data), &data); err != nil {
		t.Fatal(err)
	}
	if data["checkInId"] != ci.PublicID || data["memberId"] != "u8" || data["date"] != "2026-11-25" {
		t.Fatalf("payload = %v", data)
	}
}

func TestResumeSendsWhatWasMissedInOrderThenLiveUS91AC5(t *testing.T) {
	e := newStreamEnv(t)
	e.appendN(t, 5)
	w, _ := e.open(t, "2")
	for id := int64(3); id <= 5; id++ {
		wantEvent(t, w.next(t), id, models.StreamCheckInUpdated)
	}
	wantEvent(t, w.next(t), 5, usecase.StreamEventReady)

	// A late publish of an event already sent is not sent twice.
	e.parts.hub.Publish(events.ClubEvent{ClubID: e.clubDBID, Seq: 5, Type: models.StreamCheckInUpdated})
	w.none(t)
	// 6 committed and 7 published first: 6 is read from the log so the
	// client never sees 7 before 6, and 6's own late publish is dropped.
	e.appendN(t, 2)
	e.parts.hub.Publish(events.ClubEvent{ClubID: e.clubDBID, Seq: 7, Type: models.StreamCheckInUpdated})
	wantEvent(t, w.next(t), 6, models.StreamCheckInUpdated)
	wantEvent(t, w.next(t), 7, models.StreamCheckInUpdated)
	e.parts.hub.Publish(events.ClubEvent{ClubID: e.clubDBID, Seq: 6, Type: models.StreamCheckInUpdated})
	w.none(t)
}

func TestResumeUpToOneHundredMissedIsReplayedMoreIsResetUS91AC5(t *testing.T) {
	e := newStreamEnv(t)
	e.appendN(t, 101)
	w, _ := e.open(t, "1") // missed 100
	for id := int64(2); id <= 101; id++ {
		wantEvent(t, w.next(t), id, models.StreamCheckInUpdated)
	}
	wantEvent(t, w.next(t), 101, usecase.StreamEventReady)

	w, _ = e.open(t, "0") // missed 101
	wantEvent(t, w.next(t), 101, usecase.StreamEventReset)
	wantEvent(t, w.next(t), 101, usecase.StreamEventReady)
}

func TestResumeAfterMoreThanTenMinutesIsResetRTS4(t *testing.T) {
	e := newStreamEnv(t)
	e.appendN(t, 1) // seq 1: the last event the client saw
	e.appendN(t, 1) // seq 2: missed, 10 minutes and 1 second ago
	e.ce.clock.Advance(10*time.Minute + time.Second)
	w, _ := e.open(t, "1")
	wantEvent(t, w.next(t), 2, usecase.StreamEventReset)
	wantEvent(t, w.next(t), 2, usecase.StreamEventReady)

	e.appendN(t, 1) // seq 3, missed a moment ago: still replayed
	e.ce.clock.Advance(9*time.Minute + 59*time.Second)
	w, _ = e.open(t, "2")
	wantEvent(t, w.next(t), 3, models.StreamCheckInUpdated)
	wantEvent(t, w.next(t), 3, usecase.StreamEventReady)
}

func TestResumeBeyondTheKeptLogOrWithABadIDIsResetRTS4(t *testing.T) {
	e := newStreamEnv(t)
	e.appendN(t, 3)
	e.ce.clock.Advance(25 * time.Hour)
	if _, err := e.uc.CleanupLog(context.Background()); err != nil {
		t.Fatal(err)
	}
	if left := e.parts.log.all(); len(left) != 0 {
		t.Fatalf("events older than 24 hours kept: %+v", left)
	}
	e.appendN(t, 1) // seq 4 is kept, 2 and 3 are gone
	for _, last := range []string{"1", "abc", "-1", "99"} {
		w, _ := e.open(t, last)
		wantEvent(t, w.next(t), 4, usecase.StreamEventReset)
		wantEvent(t, w.next(t), 4, usecase.StreamEventReady)
	}
	// Up to date: nothing to send.
	w, _ := e.open(t, "4")
	wantEvent(t, w.next(t), 4, usecase.StreamEventReady)
}

func TestLaggedStreamCatchesUpFromTheLog(t *testing.T) {
	e := newStreamEnv(t)
	w, _ := e.open(t, "")
	wantEvent(t, w.next(t), 0, usecase.StreamEventReady)
	// More events than the hub buffers, published without the stream reading.
	for range 80 {
		e.appendN(t, 1)
	}
	for seq := int64(1); seq <= 80; seq++ {
		e.parts.hub.Publish(events.ClubEvent{ClubID: e.clubDBID, Seq: seq, Type: models.StreamCheckInUpdated})
	}
	for id := int64(1); id <= 80; id++ {
		wantEvent(t, w.next(t), id, models.StreamCheckInUpdated)
	}
	w.none(t)
}

func TestHeartbeatIsSentOnEveryTickRTS6(t *testing.T) {
	e := newStreamEnv(t)
	w, done := e.open(t, "")
	wantEvent(t, w.next(t), 0, usecase.StreamEventReady)
	for range 2 {
		e.tick <- time.Now()
		if l := w.next(t); !l.comment {
			t.Fatalf("got %+v, want a heartbeat comment", l)
		}
	}
	select {
	case err := <-done:
		t.Fatalf("stream ended: %v", err)
	default:
	}
}

// The session is checked again on every heartbeat: a reset by the admin CLI
// (task 043) runs in another process and can't publish SessionsRevoked.
func TestStreamEndsAtTheNextHeartbeatOnceTheSessionIsInvalidRTS7(t *testing.T) {
	for name, change := range map[string]func(e *streamEnv){
		"revoked or expired": func(e *streamEnv) { e.sessions.set("tok7", nil) },
		"must change password": func(e *streamEnv) {
			p := e.owner
			p.MustChangePassword = true
			e.sessions.set("tok7", &p)
		},
		"no longer a member": func(e *streamEnv) {
			e.ce.clubs.mu.Lock()
			for _, m := range e.ce.clubs.members {
				if m.UserID == 7 {
					now := time.Now()
					m.LeftAt = &now
				}
			}
			e.ce.clubs.mu.Unlock()
		},
	} {
		t.Run(name, func(t *testing.T) {
			e := newStreamEnv(t)
			w, done := e.open(t, "")
			wantEvent(t, w.next(t), 0, usecase.StreamEventReady)
			change(e)
			e.tick <- time.Now()
			waitEnded(t, done)
		})
	}
}

func TestRevokedSessionEndsTheStreamAtOnceUS12AC4(t *testing.T) {
	e := newStreamEnv(t)
	w, done := e.open(t, "")
	wantEvent(t, w.next(t), 0, usecase.StreamEventReady)
	e.parts.revocations.Publish(events.SessionsRevoked{UserPublicID: "u7", SessionPublicIDs: []string{"s7"}})
	waitEnded(t, done)
}

func TestTwoTabsOfTheSameUserBothGetEventsE17(t *testing.T) {
	e := newStreamEnv(t)
	tab1, _ := e.open(t, "")
	tab2, _ := e.open(t, "")
	for _, w := range []recWriter{tab1, tab2} {
		wantEvent(t, w.next(t), 0, usecase.StreamEventReady)
	}
	if _, _, err := e.checkIns.Create(context.Background(), 7, e.clubID, usecase.CreateCheckInInput{}); err != nil {
		t.Fatal(err)
	}
	for _, w := range []recWriter{tab1, tab2} {
		wantEvent(t, w.next(t), 1, models.StreamCheckInCreated)
	}
}

func TestCheckInChangesAreLoggedAndPublishedUS61US63(t *testing.T) {
	e := newStreamEnv(t)
	ctx := context.Background()
	w, _ := e.open(t, "")
	wantEvent(t, w.next(t), 0, usecase.StreamEventReady)

	ci, _, err := e.checkIns.Create(ctx, 7, e.clubID, usecase.CreateCheckInInput{Message: "วิ่งแล้ว"})
	if err != nil {
		t.Fatal(err)
	}
	wantEvent(t, w.next(t), 1, models.StreamCheckInCreated)
	// Checking in again the same day changes nothing, so nothing is sent (BR-C1).
	if _, created, err := e.checkIns.Create(ctx, 7, e.clubID, usecase.CreateCheckInInput{}); err != nil || created {
		t.Fatalf("repeat: %v %v", created, err)
	}
	w.none(t)
	// Editing the message is an update, not a new check-in (US-6.1 AC1.4).
	if _, err := e.checkIns.EditMessage(ctx, 7, e.clubID, ci.PublicID, "วิ่ง 5 กม."); err != nil {
		t.Fatal(err)
	}
	wantEvent(t, w.next(t), 2, models.StreamCheckInUpdated)
	if _, err := e.checkIns.EditMessage(ctx, 7, e.clubID, ci.PublicID, "วิ่ง 5 กม."); err != nil {
		t.Fatal(err)
	}
	w.none(t)
	if err := e.checkIns.Cancel(ctx, 7, e.clubID, ci.PublicID); err != nil {
		t.Fatal(err)
	}
	wantEvent(t, w.next(t), 3, models.StreamCheckInDeleted)
	back, _, err := e.checkIns.Create(ctx, friendOfStream, e.clubID, usecase.CreateCheckInInput{})
	if err != nil {
		t.Fatal(err)
	}
	got := w.next(t)
	wantEvent(t, got, 4, models.StreamCheckInCreated)
	var data map[string]string
	_ = json.Unmarshal([]byte(got.data), &data)
	if data["checkInId"] != back.PublicID || data["date"] != back.CheckDate.Format("2006-01-02") {
		t.Fatalf("payload = %v", data)
	}

	logged := e.parts.log.all()
	if len(logged) != 4 {
		t.Fatalf("log = %+v", logged)
	}
	for i, typ := range []string{models.StreamCheckInCreated, models.StreamCheckInUpdated, models.StreamCheckInDeleted, models.StreamCheckInCreated} {
		if logged[i].Type != typ || logged[i].Seq != int64(i+1) {
			t.Fatalf("log[%d] = %+v, want %s", i, logged[i], typ)
		}
	}
}

func TestCheckInIntoADeletedClubLogsNothing(t *testing.T) {
	e := newStreamEnv(t)
	e.parts.log.gone[e.clubDBID] = true
	_, _, err := e.checkIns.Create(context.Background(), 7, e.clubID, usecase.CreateCheckInInput{})
	wantAppError(t, err, usecase.ErrClubNotFound)
	if n := len(e.parts.log.all()); n != 0 {
		t.Fatalf("%d events logged", n)
	}
}

func TestCleanupKeepsTheLast24Hours(t *testing.T) {
	e := newStreamEnv(t)
	e.appendN(t, 2)
	e.ce.clock.Advance(23 * time.Hour)
	e.appendN(t, 1)
	e.ce.clock.Advance(time.Hour + time.Second)
	n, err := e.uc.CleanupLog(context.Background())
	if err != nil || n != 2 {
		t.Fatalf("deleted %d (%v), want 2", n, err)
	}
	if left := e.parts.log.all(); len(left) != 1 || left[0].Seq != 3 {
		t.Fatalf("left = %+v", left)
	}
}
