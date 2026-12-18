package usecase_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"

	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/internal/usecase"
	apperror "tiny-habit-club/api/shared/error"
	"tiny-habit-club/api/shared/events"
	"tiny-habit-club/api/shared/utils"
)

// socketClubs knows which users are active members of which clubs.
type socketClubs struct {
	repository.ClubRepository
	mu      sync.Mutex
	ids     map[string]uint
	members map[uint]map[uint]bool
	fail    bool
	// stale: MemberClubID still finds the club (its read came before the
	// member left), as if access ended between the two checks of Open.
	stale bool
	// slow: IsActiveMember waits until its context ends (a stuck DB).
	slow bool
}

func (f *socketClubs) MemberClubID(_ context.Context, publicID string, userID uint) (uint, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	id, ok := f.ids[publicID]
	if !ok || (!f.stale && !f.members[id][userID]) {
		return 0, repository.ErrNotFound
	}
	return id, nil
}

func (f *socketClubs) IsActiveMember(ctx context.Context, clubID, userID uint) (bool, error) {
	f.mu.Lock()
	slow := f.slow
	f.mu.Unlock()
	if slow {
		<-ctx.Done()
		return false, ctx.Err()
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail {
		return false, errors.New("db down")
	}
	return f.members[clubID][userID], nil
}

func (f *socketClubs) set(fn func(f *socketClubs)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn(f)
}

func (f *socketClubs) setMember(clubID, userID uint, member bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.members[clubID][userID] = member
}

// fakeConn is a client at the other end of a socket.
type fakeConn struct {
	in       chan []byte          // what the client sends
	out      chan json.RawMessage // what the server wrote
	pongs    chan struct{}        // one pong per value; nil channel = never answer
	autoPong bool
	pings    chan struct{}

	mu        sync.Mutex
	closed    chan struct{}
	closeCode usecase.SocketCloseCode // -1 = CloseNow
	afterEnd  int                     // writes attempted after the close
	writeErr  error                   // every write fails with it (task 042)
}

func newFakeConn() *fakeConn {
	return &fakeConn{in: make(chan []byte, 8), out: make(chan json.RawMessage, 64), pings: make(chan struct{}, 64),
		closed: make(chan struct{})}
}

func (c *fakeConn) Read(ctx context.Context) ([]byte, error) {
	select {
	case b := <-c.in:
		return b, nil
	case <-c.closed:
		return nil, errors.New("closed")
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (c *fakeConn) Write(_ context.Context, data []byte) error {
	c.mu.Lock()
	failed := c.writeErr
	c.mu.Unlock()
	if failed != nil {
		return failed
	}
	select {
	case <-c.closed:
		c.mu.Lock()
		c.afterEnd++
		c.mu.Unlock()
		return errors.New("closed")
	default:
	}
	c.out <- append(json.RawMessage(nil), data...)
	return nil
}

func (c *fakeConn) Ping(ctx context.Context) error {
	c.pings <- struct{}{}
	if c.autoPong {
		return nil
	}
	select {
	case <-c.pongs:
		return nil
	case <-c.closed:
		return errors.New("closed")
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (c *fakeConn) Close(code usecase.SocketCloseCode, _ string) error {
	c.end(code)
	return nil
}

func (c *fakeConn) CloseNow() error {
	c.end(-1)
	return nil
}

func (c *fakeConn) end(code usecase.SocketCloseCode) {
	c.mu.Lock()
	defer c.mu.Unlock()
	select {
	case <-c.closed:
	default:
		c.closeCode = code
		close(c.closed)
	}
}

func (c *fakeConn) code() usecase.SocketCloseCode {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closeCode
}

func (c *fakeConn) next(t *testing.T) usecase.SocketMessage {
	t.Helper()
	select {
	case raw := <-c.out:
		var m usecase.SocketMessage
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("not JSON: %s", raw)
		}
		return m
	case <-time.After(time.Second):
		t.Fatal("nothing written")
		return usecase.SocketMessage{}
	}
}

func (c *fakeConn) nothingWritten(t *testing.T) {
	t.Helper()
	select {
	case raw := <-c.out:
		t.Fatalf("unexpected write %s", raw)
	default:
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.afterEnd > 0 {
		t.Fatalf("%d writes after the close", c.afterEnd)
	}
}

func (c *fakeConn) pinged(t *testing.T) {
	t.Helper()
	select {
	case <-c.pings:
	case <-time.After(time.Second):
		t.Fatal("no ping")
	}
}

// timerReq is one wait the socket asked for, fired by the test.
type timerReq struct {
	d    time.Duration
	fire chan time.Time
}

type socketEnv struct {
	clubs       *socketClubs
	sessions    *fakeSessionChecker
	revocations *events.SessionRevocations
	access      *events.ClubAccess
	hub         *events.ClubSocketHub
	chat        *fakeChat
	presence    *fakePresence
	clock       *syncClock
	graces      chan graceReq
	uc          usecase.ClubSocketUsecase
	tick        chan time.Time
	tickEvery   chan time.Duration
	timers      chan timerReq
	owner       utils.Principal
	friend      utils.Principal
}

const (
	socketClub   = uint(1)
	socketClubID = "club-1"
)

// newSocketEnv: users 7 (owner) and 8 are members of club 1; both have a session.
func newSocketEnv(t *testing.T) *socketEnv {
	t.Helper()
	e := &socketEnv{
		clubs: &socketClubs{ids: map[string]uint{socketClubID: socketClub},
			members: map[uint]map[uint]bool{socketClub: {7: true, 8: true}}},
		sessions:    &fakeSessionChecker{ok: map[string]utils.Principal{}},
		revocations: events.NewSessionRevocations(),
		access:      events.NewClubAccess(),
		tick:        make(chan time.Time),
		tickEvery:   make(chan time.Duration, 16),
		timers:      make(chan timerReq, 16),
		owner:       utils.Principal{UserID: 7, UserPublicID: "u7", SessionID: 70, SessionPublicID: "s7"},
		friend:      utils.Principal{UserID: 8, UserPublicID: "u8", SessionID: 80, SessionPublicID: "s8"},
	}
	e.sessions.set("tok7", &e.owner)
	e.sessions.set("tok8", &e.friend)
	e.clock = &syncClock{t: time.Date(2026, 11, 25, 13, 0, 0, 0, time.UTC)}
	e.presence = newFakePresence(e.clubs)
	e.graces = make(chan graceReq, 16)
	e.hub = events.NewClubSocketHub(e.revocations, e.access, e.clock)
	e.hub.SetPresenceTiming(events.PresenceGrace, func(d time.Duration, f func()) func() bool {
		g := graceReq{d: d, fire: make(chan struct{}), stop: make(chan struct{})}
		go func() {
			select {
			case <-g.fire:
				f()
			case <-g.stop:
			}
		}()
		e.graces <- g
		var once sync.Once
		return func() bool {
			stopped := false
			once.Do(func() { close(g.stop); stopped = true })
			return stopped
		}
	})
	e.chat = &fakeChat{hub: e.hub, clubs: e.clubs}
	e.uc = usecase.NewClubSocketUsecase(testConfig(t), e.clubs, e.chat, e.presence, e.hub, e.sessions, zap.NewNop())
	usecase.SetSocketTiming(e.uc,
		func(d time.Duration) (<-chan time.Time, func()) {
			e.tickEvery <- d
			return e.tick, func() {}
		},
		func(d time.Duration) <-chan time.Time {
			r := timerReq{d: d, fire: make(chan time.Time, 1)}
			e.timers <- r
			return r.fire
		})
	return e
}

// run opens p's socket and runs it on a fake connection; done gets Run's result.
func (e *socketEnv) run(t *testing.T, p utils.Principal, token string) (*fakeConn, chan error) {
	t.Helper()
	s, err := e.uc.Open(context.Background(), p, token, socketClubID)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	c := newFakeConn()
	done := make(chan error, 1)
	go func() { done <- s.Run(context.Background(), c) }()
	select {
	case <-e.tickEvery: // the heartbeat is running
	case <-time.After(time.Second):
		t.Fatal("heartbeat not started")
	}
	return c, done
}

func (e *socketEnv) heartbeat(t *testing.T) {
	t.Helper()
	select {
	case e.tick <- time.Time{}:
	case <-time.After(time.Second):
		t.Fatal("socket not waiting for the heartbeat")
	}
}

func (e *socketEnv) timer(t *testing.T) timerReq {
	t.Helper()
	select {
	case r := <-e.timers:
		return r
	case <-time.After(time.Second):
		t.Fatal("no pong deadline set")
		return timerReq{}
	}
}

func ended(t *testing.T, done chan error) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("socket still running")
	}
}

func wantClosed(t *testing.T, c *fakeConn, done chan error, code usecase.SocketCloseCode) {
	t.Helper()
	ended(t, done)
	if got := c.code(); got != code {
		t.Fatalf("close code = %d, want %d", got, code)
	}
}

func payloadOf(t *testing.T, m usecase.SocketMessage) map[string]string {
	t.Helper()
	var p map[string]string
	if err := json.Unmarshal(m.Payload, &p); err != nil {
		t.Fatalf("payload %s: %v", m.Payload, err)
	}
	return p
}

func TestSocketRefusesOutsidersBeforeTheUpgradeE12RTW1(t *testing.T) {
	e := newSocketEnv(t)
	outsider := utils.Principal{UserID: 99, UserPublicID: "u99", SessionPublicID: "s99"}
	for _, club := range []string{socketClubID, "no-such-club"} {
		_, err := e.uc.Open(context.Background(), outsider, "tok99", club)
		wantAppError(t, err, usecase.ErrClubNotFound)
	}
	_, err := e.uc.Open(context.Background(), e.owner, "tok7", "no-such-club")
	wantAppError(t, err, usecase.ErrClubNotFound)
	if e.hub.Connections(socketClub) != 0 {
		t.Fatal("refused connection still subscribed")
	}
}

// Access that ended between Open's lookup and its subscription is caught by
// the check after subscribing (no event would come for it): 404 and nothing
// left in the hub; a failing check is an internal error (task 049's pattern).
func TestSocketOpenChecksMembershipAgainAfterSubscribing(t *testing.T) {
	e := newSocketEnv(t)
	e.clubs.set(func(f *socketClubs) {
		f.stale = true
		f.members[socketClub][8] = false
	})
	_, err := e.uc.Open(context.Background(), e.friend, "tok8", socketClubID)
	wantAppError(t, err, usecase.ErrClubNotFound)
	if e.hub.Connections(socketClub) != 0 {
		t.Fatal("refused connection still subscribed")
	}

	e.clubs.set(func(f *socketClubs) { f.fail = true })
	_, err = e.uc.Open(context.Background(), e.owner, "tok7", socketClubID)
	if ae, ok := apperror.As(err); !ok || ae.HTTPStatus != http.StatusInternalServerError {
		t.Fatalf("err = %v, want an internal error", err)
	}
	if e.hub.Connections(socketClub) != 0 {
		t.Fatal("failed connection still subscribed")
	}
}

// A check stuck on a slow database gives up after the check timeout and
// closes with 1011 (reconnect later), so it can't hold the socket, and the
// revocation that would close it, for long.
func TestStuckHeartbeatCheckClosesWithInternalError(t *testing.T) {
	e := newSocketEnv(t)
	usecase.SetSocketCheckTimeout(e.uc, 20*time.Millisecond)
	c, done := e.run(t, e.owner, "tok7")
	c.autoPong = true
	e.clubs.set(func(f *socketClubs) { f.slow = true })
	e.heartbeat(t)
	wantClosed(t, c, done, usecase.SocketCloseInternal)
}

// Ping every 20 s, wait 10 s for the pong: a client that stopped answering
// right after a pong is dropped within 20 + 10 = 30 s (RT-W7, F11 AC3). The
// ticker and the pong timer are fake: the test fires them.
func TestSocketWithoutPongIsClosedWithin30SecondsRTW7(t *testing.T) {
	e := newSocketEnv(t)
	s, err := e.uc.Open(context.Background(), e.owner, "tok7", socketClubID)
	if err != nil {
		t.Fatal(err)
	}
	c := newFakeConn()
	done := make(chan error, 1)
	go func() { done <- s.Run(context.Background(), c) }()
	if every := <-e.tickEvery; every != 20*time.Second {
		t.Fatalf("ping every %v, want 20s", every)
	}

	e.heartbeat(t)
	c.pinged(t)
	deadline := e.timer(t)
	if deadline.d != 10*time.Second {
		t.Fatalf("waits %v for the pong, want 10s (30s after the last one)", deadline.d)
	}
	deadline.fire <- time.Time{}
	wantClosed(t, c, done, -1) // dead: no close handshake to wait for
	if e.hub.Connections(socketClub) != 0 {
		t.Fatal("dead connection still subscribed")
	}
	c.nothingWritten(t)
}

// A client that answers stays open heartbeat after heartbeat, and each pong
// moves the deadline (RT-W7).
func TestSocketThatAnswersPingsStaysOpenRTW7(t *testing.T) {
	e := newSocketEnv(t)
	c, done := e.run(t, e.owner, "tok7")
	c.pongs = make(chan struct{}, 8)
	for range 5 {
		c.pongs <- struct{}{}
		e.heartbeat(t)
		c.pinged(t)
		if d := e.timer(t).d; d != 10*time.Second {
			t.Fatalf("pong deadline %v, want 10s", d)
		}
	}
	select {
	case <-done:
		t.Fatal("closed though it answered")
	case <-time.After(20 * time.Millisecond):
	}
}

// The session and the membership are checked again at every heartbeat: an
// admin reset from the CLI (task 043, another process), an expired access
// token (RT-W10), a forced password change or a membership the bus didn't
// report all close the socket with the matching code.
func TestSocketChecksSessionAndMembershipAtEveryHeartbeatRTW10(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(e *socketEnv)
		code   usecase.SocketCloseCode
	}{
		{"session gone", func(e *socketEnv) { e.sessions.set("tok7", nil) }, usecase.SocketCloseSession},
		{"another user's token", func(e *socketEnv) { e.sessions.set("tok7", &e.friend) }, usecase.SocketCloseSession},
		{"must change password", func(e *socketEnv) {
			p := e.owner
			p.MustChangePassword = true
			e.sessions.set("tok7", &p)
		}, usecase.SocketClosePasswordChange},
		{"not a member", func(e *socketEnv) { e.clubs.setMember(socketClub, 7, false) }, usecase.SocketCloseGone},
		{"membership unknown", func(e *socketEnv) { e.clubs.set(func(f *socketClubs) { f.fail = true }) }, usecase.SocketCloseInternal},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newSocketEnv(t)
			c, done := e.run(t, e.owner, "tok7")
			c.autoPong = true
			e.heartbeat(t) // still fine
			c.pinged(t)
			e.timer(t)
			tc.change(e)
			// The first check may itself run after the change and close the
			// socket: then nobody takes the second tick.
			select {
			case e.tick <- time.Time{}:
			case <-c.closed:
			case <-time.After(time.Second):
				t.Fatal("socket neither waiting nor closed")
			}
			wantClosed(t, c, done, tc.code)
			c.nothingWritten(t)
		})
	}
}

// Leaving or being removed: every connection of that member gets
// access.revoked {reason} and closes; the others stay (RT-W9, E5, E17).
func TestLeavingOrRemovalSendsAccessRevokedThenClosesRTW9(t *testing.T) {
	for _, reason := range []events.RevokeReason{events.RevokeLeft, events.RevokeRemoved} {
		t.Run(string(reason), func(t *testing.T) {
			e := newSocketEnv(t)
			tab1, done1 := e.run(t, e.friend, "tok8")
			tab2, done2 := e.run(t, e.friend, "tok8")
			owner, ownerDone := e.run(t, e.owner, "tok7")

			e.access.PublishMembershipRevoked(events.MembershipRevoked{ClubID: socketClub, UserID: 8, Reason: reason})
			for _, tab := range []struct {
				c    *fakeConn
				done chan error
			}{{tab1, done1}, {tab2, done2}} {
				m := tab.c.next(t)
				if m.Type != "access.revoked" || payloadOf(t, m)["reason"] != string(reason) {
					t.Fatalf("got %+v", m)
				}
				wantClosed(t, tab.c, tab.done, usecase.SocketCloseGone)
				tab.c.nothingWritten(t)
			}
			select {
			case <-ownerDone:
				t.Fatal("owner's socket closed")
			default:
			}
			owner.nothingWritten(t)
			if e.hub.Connections(socketClub) != 1 {
				t.Fatalf("connections = %d, want 1", e.hub.Connections(socketClub))
			}
		})
	}
}

func TestDeletingTheClubSendsClubDeletedToEverySocketRTW9(t *testing.T) {
	e := newSocketEnv(t)
	a, doneA := e.run(t, e.owner, "tok7")
	b, doneB := e.run(t, e.friend, "tok8")
	e.access.PublishClubDeleted(events.ClubDeleted{ClubID: socketClub})
	for _, x := range []struct {
		c    *fakeConn
		done chan error
	}{{a, doneA}, {b, doneB}} {
		if m := x.c.next(t); m.Type != "club.deleted" {
			t.Fatalf("got %+v", m)
		}
		wantClosed(t, x.c, x.done, usecase.SocketCloseGone)
	}
}

// Logout or a password change closes the session's sockets at once, without
// a message: the client's refresh then fails and it goes to Login (E7).
func TestLogoutClosesTheSessionsSocketsUS12AC4(t *testing.T) {
	e := newSocketEnv(t)
	c, done := e.run(t, e.owner, "tok7")
	other, otherDone := e.run(t, e.friend, "tok8")
	e.revocations.Publish(events.SessionsRevoked{UserPublicID: "u7", SessionPublicIDs: []string{"s7"}})
	wantClosed(t, c, done, usecase.SocketCloseSession)
	c.nothingWritten(t)
	select {
	case <-otherDone:
		t.Fatal("other session's socket closed")
	default:
	}
	other.nothingWritten(t)
}

// Shutdown closes every socket with "going away", waits for them, and a
// socket that runs after it is closed the same way at once.
func TestShutdownClosesEverySocketAndRefusesNewOnes(t *testing.T) {
	e := newSocketEnv(t)
	c, done := e.run(t, e.owner, "tok7")
	late, err := e.uc.Open(context.Background(), e.friend, "tok8", socketClubID)
	if err != nil {
		t.Fatal(err)
	}
	stopped := make(chan struct{})
	go func() {
		e.uc.Shutdown(context.Background())
		close(stopped)
	}()
	wantClosed(t, c, done, usecase.SocketCloseGoingAway)
	select {
	case <-stopped:
	case <-time.After(time.Second):
		t.Fatal("Shutdown didn't return")
	}
	lateConn := newFakeConn()
	if err := late.Run(context.Background(), lateConn); err != nil {
		t.Fatal(err)
	}
	if lateConn.code() != usecase.SocketCloseGoingAway {
		t.Fatalf("late socket close code = %d", lateConn.code())
	}
}

// The client's own heartbeat: ping gets a pong with the same id. Anything
// not understood gets an error with its id; the socket stays open.
func TestSocketAnswersClientPingsAndRejectsUnknownMessages(t *testing.T) {
	e := newSocketEnv(t)
	c, done := e.run(t, e.owner, "tok7")
	c.in <- []byte(`{"type":"ping","id":"p1"}`)
	if m := c.next(t); m.Type != "pong" || m.ID != "p1" {
		t.Fatalf("got %+v", m)
	}
	c.in <- []byte(`{"type":"chat.dance","id":"x9"}`)
	if m := c.next(t); m.Type != "error" || m.ID != "x9" || payloadOf(t, m)["code"] != "UNSUPPORTED_MESSAGE" {
		t.Fatalf("got %+v", m)
	}
	c.in <- []byte(`not json`)
	if m := c.next(t); m.Type != "error" || payloadOf(t, m)["code"] != "BAD_MESSAGE" {
		t.Fatalf("got %+v", m)
	}
	select {
	case <-done:
		t.Fatal("closed")
	default:
	}
}

// The client going away ends Run and releases the subscription.
func TestClientClosingEndsTheSocket(t *testing.T) {
	e := newSocketEnv(t)
	c, done := e.run(t, e.owner, "tok7")
	c.end(1000) // the peer closed
	ended(t, done)
	if e.hub.Connections(socketClub) != 0 {
		t.Fatal("closed connection still subscribed")
	}
}
