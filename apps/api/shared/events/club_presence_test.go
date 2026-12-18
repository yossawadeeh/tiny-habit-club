package events

import (
	"sync"
	"testing"
	"time"
)

var t0 = time.Date(2026, 11, 25, 13, 0, 0, 0, time.UTC)

// testClock is a goroutine-safe clock the test moves by hand.
type testClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *testClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *testClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

// graceTimer is one grace the hub started; the test ends it with fire.
type graceTimer struct {
	d       time.Duration
	f       func()
	mu      sync.Mutex
	stopped bool
}

func (g *graceTimer) fire() {
	g.mu.Lock()
	stopped := g.stopped
	g.mu.Unlock()
	if !stopped {
		g.f()
	}
}

func (g *graceTimer) isStopped() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.stopped
}

type presenceEnv struct {
	h      *ClubSocketHub
	access *ClubAccess
	clock  *testClock
	mu     sync.Mutex
	timers []*graceTimer
	saved  []LastSeen
}

func newPresenceEnv() *presenceEnv {
	e := &presenceEnv{access: NewClubAccess(), clock: &testClock{t: t0}}
	e.h = NewClubSocketHub(NewSessionRevocations(), e.access, e.clock)
	e.h.SetPresenceTiming(PresenceGrace, func(d time.Duration, f func()) func() bool {
		g := &graceTimer{d: d, f: f}
		e.mu.Lock()
		e.timers = append(e.timers, g)
		e.mu.Unlock()
		return func() bool {
			g.mu.Lock()
			defer g.mu.Unlock()
			was := !g.stopped
			g.stopped = true
			return was
		}
	})
	e.h.OnOffline(func(ls LastSeen) { e.saved = append(e.saved, ls) }) // under the hub's lock
	return e
}

func (e *presenceEnv) lastTimer(t *testing.T) *graceTimer {
	t.Helper()
	e.mu.Lock()
	defer e.mu.Unlock()
	if len(e.timers) == 0 {
		t.Fatal("no grace started")
	}
	return e.timers[len(e.timers)-1]
}

func (e *presenceEnv) timerCount() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.timers)
}

func (e *presenceEnv) savedLastSeen() []LastSeen {
	e.h.mu.Lock()
	defer e.h.mu.Unlock()
	return append([]LastSeen(nil), e.saved...)
}

// changes drains what s has been told so far.
func changes(s *ClubSocketSubscription) []PresenceChange {
	var out []PresenceChange
	for {
		select {
		case c := <-s.Presence():
			out = append(out, c)
		default:
			return out
		}
	}
}

func online(t *testing.T, h *ClubSocketHub, member string) PresenceState {
	t.Helper()
	_, snap := h.PresenceSnapshot(1)
	return snap[member]
}

// Two tabs count as one member: closing one changes nothing; closing the
// last turns them offline once the grace is over, last seen when it closed
// (US-11.1 AC1, AC3, AC4, E17, RT-W8, RT-W13).
func TestPresenceCountsMembersNotTabs(t *testing.T) {
	e := newPresenceEnv()
	watcher := present(e.h.Subscribe(1, 8, "u8", "s8"))
	tab1 := present(e.h.Subscribe(1, 7, "u7", "s7"))
	tab2 := present(e.h.Subscribe(1, 7, "u7", "s7"))
	got := changes(watcher)
	if len(got) != 2 || !got[0].Online || got[0].MemberID != "u8" || !got[1].Online || got[1].MemberID != "u7" {
		t.Fatalf("changes = %+v, want u8 then u7 online once each", got)
	}

	tab1.Close()
	if !online(t, e.h, "u7").Online || len(changes(watcher)) != 0 || e.timerCount() != 0 {
		t.Fatal("closing one of two tabs changed the presence")
	}

	e.clock.advance(time.Minute)
	closedAt := e.clock.Now()
	tab2.Close()
	g := e.lastTimer(t)
	if g.d != PresenceGrace || !online(t, e.h, "u7").Online || len(changes(watcher)) != 0 {
		t.Fatal("went offline before the grace was over")
	}
	e.clock.advance(PresenceGrace)
	g.fire()
	got = changes(watcher)
	if len(got) != 1 || got[0].Online || got[0].Left || got[0].MemberID != "u7" || !got[0].LastSeenAt.Equal(closedAt) {
		t.Fatalf("changes = %+v, want u7 offline last seen %v", got, closedAt)
	}
	if st := online(t, e.h, "u7"); st.Online || !st.LastSeenAt.Equal(closedAt) {
		t.Fatalf("snapshot = %+v", st)
	}
	if saved := e.savedLastSeen(); len(saved) != 1 || saved[0] != (LastSeen{ClubID: 1, UserID: 7, At: closedAt}) {
		t.Fatalf("stored %+v", saved)
	}
}

// A reconnect within the grace (a refresh, or the 4401 close of an expired
// access token) is no change at all: no offline, no online, no last seen.
func TestPresenceReconnectWithinTheGraceChangesNothing(t *testing.T) {
	e := newPresenceEnv()
	watcher := present(e.h.Subscribe(1, 8, "u8", "s8"))
	tab := present(e.h.Subscribe(1, 7, "u7", "s7"))
	changes(watcher)
	tab.Close()
	g := e.lastTimer(t)
	e.clock.advance(3 * time.Second)
	again := present(e.h.Subscribe(1, 7, "u7", "s7"))
	if !g.isStopped() {
		t.Fatal("grace still running after the reconnect")
	}
	g.fire() // a timer that fired anyway, racing the reconnect
	if got := changes(watcher); len(got) != 0 {
		t.Fatalf("changes = %+v, want none", got)
	}
	if !online(t, e.h, "u7").Online || len(e.savedLastSeen()) != 0 {
		t.Fatal("reconnect within the grace turned offline")
	}
	// The grace of a later close is its own.
	again.Close()
	e.lastTimer(t).fire()
	if got := changes(watcher); len(got) != 1 || got[0].Online {
		t.Fatalf("changes = %+v, want offline", got)
	}
}

// A connection dropped for not answering pings was already silent for 30 s:
// its member turns offline at once, no grace on top (RT-W7, AC3).
func TestPresenceSilentConnectionTurnsOfflineAtOnce(t *testing.T) {
	e := newPresenceEnv()
	watcher := present(e.h.Subscribe(1, 8, "u8", "s8"))
	tab := present(e.h.Subscribe(1, 7, "u7", "s7"))
	changes(watcher)
	tab.CloseDead()
	got := changes(watcher)
	if len(got) != 1 || got[0].Online || !got[0].LastSeenAt.Equal(t0) || e.timerCount() != 0 {
		t.Fatalf("changes = %+v, timers %d", got, e.timerCount())
	}
}

// A member who leaves or is removed drops out at once, even within a grace:
// no last seen is stored for them and the club is told they left (RT-W9).
func TestPresenceRevokedMemberLeavesWithoutLastSeen(t *testing.T) {
	for _, tc := range []struct {
		name string
		lose func(e *presenceEnv, tab *ClubSocketSubscription)
	}{
		{"removed while open", func(e *presenceEnv, _ *ClubSocketSubscription) {
			e.access.PublishMembershipRevoked(MembershipRevoked{ClubID: 1, UserID: 7, Reason: RevokeRemoved})
		}},
		{"left within the grace", func(e *presenceEnv, tab *ClubSocketSubscription) {
			tab.Close()
			e.access.PublishMembershipRevoked(MembershipRevoked{ClubID: 1, UserID: 7, Reason: RevokeLeft})
		}},
		{"found gone by a heartbeat", func(_ *presenceEnv, tab *ClubSocketSubscription) {
			tab.CloseGone()
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newPresenceEnv()
			watcher := present(e.h.Subscribe(1, 8, "u8", "s8"))
			tab := present(e.h.Subscribe(1, 7, "u7", "s7"))
			changes(watcher)
			tc.lose(e, tab)
			got := changes(watcher)
			if len(got) != 1 || !got[0].Left || got[0].MemberID != "u7" {
				t.Fatalf("changes = %+v, want u7 left", got)
			}
			if e.timerCount() > 0 {
				e.lastTimer(t).fire()
			}
			if _, ok := e.h.PresenceSnapshot(1); ok["u7"] != (PresenceState{}) {
				t.Fatal("ex-member still in the presence")
			}
			if len(e.savedLastSeen()) != 0 || len(changes(watcher)) != 0 {
				t.Fatal("ex-member got a last seen")
			}
		})
	}
}

// A snapshot has every change up to its version; later ones are numbered
// after it, so a connection neither misses nor repeats one.
func TestPresenceSnapshotVersionOrdersLaterChanges(t *testing.T) {
	e := newPresenceEnv()
	me := present(e.h.Subscribe(1, 8, "u8", "s8"))
	friend := present(e.h.Subscribe(1, 7, "u7", "s7"))
	v, snap := e.h.PresenceSnapshot(1)
	if v != 2 || !snap["u7"].Online || !snap["u8"].Online {
		t.Fatalf("v %d snap %+v", v, snap)
	}
	for _, c := range changes(me) {
		if c.Version > v {
			t.Fatalf("change %+v after the snapshot", c)
		}
	}
	friend.CloseDead()
	got := changes(me)
	if len(got) != 1 || got[0].Version != v+1 {
		t.Fatalf("changes = %+v, want version %d", got, v+1)
	}
	if other, _ := e.h.PresenceSnapshot(2); other != 0 {
		t.Fatal("another club has a version")
	}
}

// A connection too far behind is told to take a fresh snapshot instead of
// holding up the hub.
func TestPresenceOverflowSignalsAGap(t *testing.T) {
	e := newPresenceEnv()
	slow := present(e.h.Subscribe(1, 8, "u8", "s8"))
	for i := 0; i < presenceBuffer+3; i++ {
		present(e.h.Subscribe(1, uint(100+i), "x", "s")).CloseDead()
	}
	if len(slow.Presence()) != presenceBuffer || len(slow.PresenceGap()) != 1 {
		t.Fatalf("buffered %d, gap %d", len(slow.Presence()), len(slow.PresenceGap()))
	}
}

// At shutdown everyone online, or within a grace, is last seen then (or when
// their last tab closed) without telling anyone: all connections are closing.
// A timer that fires afterwards stores nothing more.
func TestPresenceShutdownStoresLastSeenOnce(t *testing.T) {
	e := newPresenceEnv()
	watcher := present(e.h.Subscribe(1, 8, "u8", "s8"))
	tab := present(e.h.Subscribe(1, 7, "u7", "s7"))
	changes(watcher)
	tab.Close()
	pending := e.lastTimer(t)
	closedAt := e.clock.Now()
	e.clock.advance(5 * time.Second)
	e.h.CloseAll()
	pending.fire()
	saved := e.savedLastSeen()
	want := map[uint]time.Time{7: closedAt, 8: closedAt.Add(5 * time.Second)}
	if len(saved) != 2 {
		t.Fatalf("stored %+v", saved)
	}
	for _, ls := range saved {
		if !ls.At.Equal(want[ls.UserID]) {
			t.Fatalf("user %d last seen %v, want %v", ls.UserID, ls.At, want[ls.UserID])
		}
	}
	if got := changes(watcher); len(got) != 0 {
		t.Fatalf("told %+v while stopping", got)
	}
}

// A deleted club's presence goes with it.
func TestPresenceOfADeletedClubIsForgotten(t *testing.T) {
	e := newPresenceEnv()
	present(e.h.Subscribe(1, 7, "u7", "s7"))
	e.access.PublishClubDeleted(ClubDeleted{ClubID: 1})
	if v, snap := e.h.PresenceSnapshot(1); v != 0 || len(snap) != 0 || len(e.savedLastSeen()) != 0 {
		t.Fatalf("v %d snap %+v saved %+v", v, snap, e.savedLastSeen())
	}
}

// present counts s as the tests' connections are upgraded ones.
func present(s *ClubSocketSubscription) *ClubSocketSubscription {
	s.Present()
	return s
}

// A grace timer that had already fired, but waited for the lock while the
// member reconnected and closed again, must not end the new grace early.
func TestPresenceStaleGraceTimerDoesNothing(t *testing.T) {
	e := newPresenceEnv()
	watcher := present(e.h.Subscribe(1, 8, "u8", "s8"))
	tab := present(e.h.Subscribe(1, 7, "u7", "s7"))
	changes(watcher)
	tab.Close()
	old := e.lastTimer(t)
	again := present(e.h.Subscribe(1, 7, "u7", "s7"))
	again.Close()
	fresh := e.lastTimer(t)
	if fresh == old {
		t.Fatal("no new grace")
	}
	old.f() // fired before the reconnect stopped it; ran only now
	if got := changes(watcher); len(got) != 0 || !online(t, e.h, "u7").Online {
		t.Fatalf("old timer turned offline early: %+v", got)
	}
	fresh.fire()
	if got := changes(watcher); len(got) != 1 || got[0].Online {
		t.Fatalf("changes = %+v, want offline", got)
	}
}

// A member dropped from the presence (left, removed) who joins again: a
// connection of theirs from before can't change the new presence.
func TestPresenceOldConnectionOfARejoinedMemberIsIgnored(t *testing.T) {
	e := newPresenceEnv()
	old := present(e.h.Subscribe(1, 7, "u7", "s7"))
	e.h.mu.Lock()
	e.h.forget(1, 7) // as on MembershipRevoked, racing the old connection's close
	e.h.mu.Unlock()
	fresh := present(e.h.Subscribe(1, 7, "u7", "s7"))
	old.Close()
	if e.timerCount() != 0 || !online(t, e.h, "u7").Online {
		t.Fatal("the old connection's close touched the new presence")
	}
	fresh.Close()
	if e.timerCount() != 1 {
		t.Fatal("the new connection's close started no grace")
	}
}

// A subscription that never became a WebSocket (refused, or the web
// client's plain-GET probe) shows nobody online and stores nothing.
func TestPresenceCountsOnlyUpgradedConnections(t *testing.T) {
	e := newPresenceEnv()
	watcher := present(e.h.Subscribe(1, 8, "u8", "s8"))
	changes(watcher)
	probe := e.h.Subscribe(1, 7, "u7", "s7")
	if got := changes(watcher); len(got) != 0 || online(t, e.h, "u7").Online {
		t.Fatalf("not upgraded but online: %+v", got)
	}
	probe.Close()
	probe.Present() // too late: closed
	if e.timerCount() != 0 || len(changes(watcher)) != 0 || len(e.savedLastSeen()) != 0 {
		t.Fatal("a probe left a trace")
	}
}
