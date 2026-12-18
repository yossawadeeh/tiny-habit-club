package usecase_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/shared/events"
)

// fakePresence keeps last seen per (club, user) for the active members of
// socketClubs, as club_members does.
type fakePresence struct {
	clubs *socketClubs
	mu    sync.Mutex
	seen  map[[2]uint]time.Time
	fail  bool
	saved chan [2]uint
}

func newFakePresence(clubs *socketClubs) *fakePresence {
	return &fakePresence{clubs: clubs, seen: map[[2]uint]time.Time{}, saved: make(chan [2]uint, 16)}
}

func (f *fakePresence) ActiveMembers(_ context.Context, clubID uint) ([]repository.MemberLastSeen, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail {
		return nil, errors.New("db down")
	}
	f.clubs.mu.Lock()
	defer f.clubs.mu.Unlock()
	var out []repository.MemberLastSeen
	for _, id := range []uint{7, 8, 9} { // a stable order
		if !f.clubs.members[clubID][id] {
			continue
		}
		m := repository.MemberLastSeen{UserID: id, PublicID: fmt.Sprintf("u%d", id)}
		if t, ok := f.seen[[2]uint{clubID, id}]; ok {
			m.LastSeenAt = &t
		}
		out = append(out, m)
	}
	return out, nil
}

func (f *fakePresence) SetLastSeen(_ context.Context, clubID, userID uint, at time.Time) error {
	f.clubs.mu.Lock()
	active := f.clubs.members[clubID][userID]
	f.clubs.mu.Unlock()
	f.mu.Lock()
	if active && at.After(f.seen[[2]uint{clubID, userID}]) {
		f.seen[[2]uint{clubID, userID}] = at
	}
	f.mu.Unlock()
	f.saved <- [2]uint{clubID, userID}
	return nil
}

func (f *fakePresence) lastSeen(clubID, userID uint) (time.Time, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, ok := f.seen[[2]uint{clubID, userID}]
	return t, ok
}

// graceReq is one presence grace the hub started; the test ends it.
type graceReq struct {
	d    time.Duration
	fire chan struct{}
	stop chan struct{}
}

func (e *socketEnv) grace(t *testing.T) graceReq {
	t.Helper()
	select {
	case g := <-e.graces:
		return g
	case <-time.After(time.Second):
		t.Fatal("no presence grace started")
		return graceReq{}
	}
}

func (e *socketEnv) noGrace(t *testing.T) {
	t.Helper()
	select {
	case g := <-e.graces:
		t.Fatalf("a grace of %v started", g.d)
	default:
	}
}

func (e *socketEnv) wantSaved(t *testing.T, userID uint) {
	t.Helper()
	select {
	case k := <-e.presence.saved:
		if k != [2]uint{socketClub, userID} {
			t.Fatalf("stored last seen of %v, want user %d", k, userID)
		}
	case <-time.After(time.Second):
		t.Fatal("last seen not stored")
	}
}

func (e *socketEnv) nothingSaved(t *testing.T) {
	t.Helper()
	select {
	case k := <-e.presence.saved:
		t.Fatalf("stored last seen of %v", k)
	case <-time.After(20 * time.Millisecond):
	}
}

type presencePayload struct {
	Members    []usecase.PresenceMember `json:"members"`
	MemberID   string                   `json:"memberId"`
	LastSeenAt *string                  `json:"lastSeenAt"`
}

func presenceOf(t *testing.T, m usecase.SocketMessage, typ string) presencePayload {
	t.Helper()
	if m.Type != typ {
		t.Fatalf("got %s %s, want %s", m.Type, m.Payload, typ)
	}
	var p presencePayload
	if err := json.Unmarshal(m.Payload, &p); err != nil {
		t.Fatal(err)
	}
	return p
}

func (e *socketEnv) sync(t *testing.T, c *fakeConn) map[string]usecase.PresenceMember {
	t.Helper()
	c.in <- []byte(`{"type":"presence.sync"}`)
	out := map[string]usecase.PresenceMember{}
	for _, m := range presenceOf(t, c.next(t), "presence.snapshot").Members {
		out[m.MemberID] = m
	}
	return out
}

// leave: the client closes its tab.
func leave(t *testing.T, c *fakeConn, done chan error) {
	t.Helper()
	c.end(1000)
	ended(t, done)
}

func bangkok(t time.Time) string {
	return t.In(time.FixedZone("ICT", 7*3600)).Format(time.RFC3339)
}

// presence.sync gets every active member: online while connected, else last
// seen from the database; a member who left is not there (US-11.1, RT-W9).
// Nothing about presence comes before it.
func TestPresenceSnapshotListsActiveMembersUS111(t *testing.T) {
	e := newSocketEnv(t)
	seen := e.clock.Now().Add(-15 * time.Minute)
	e.presence.seen[[2]uint{socketClub, 8}] = seen
	e.presence.seen[[2]uint{socketClub, 9}] = seen // left: not listed
	me, _ := e.run(t, e.owner, "tok7")
	e.run(t, e.friend, "tok8")
	me.nothingWritten(t)

	snap := e.sync(t, me)
	if len(snap) != 2 || !snap["u7"].Online || snap["u7"].LastSeenAt != nil {
		t.Fatalf("snapshot = %+v", snap)
	}
	if !snap["u8"].Online { // the friend's tab is open
		t.Fatalf("friend = %+v", snap["u8"])
	}
	me.nothingWritten(t) // the friend's online came before the snapshot: not again
}

// An offline member's last seen comes from the database when this process
// hasn't seen them leave (say after a restart).
func TestPresenceSnapshotTakesLastSeenFromTheDatabase(t *testing.T) {
	e := newSocketEnv(t)
	seen := e.clock.Now().Add(-15 * time.Minute)
	e.presence.seen[[2]uint{socketClub, 8}] = seen
	me, _ := e.run(t, e.owner, "tok7")
	snap := e.sync(t, me)
	if f := snap["u8"]; f.Online || f.LastSeenAt == nil || *f.LastSeenAt != bangkok(seen) {
		t.Fatalf("friend = %+v, want last seen %s", f, bangkok(seen))
	}
}

// Two tabs are one member: closing one tells nobody; closing the last turns
// them offline after the grace with the time it closed, stored as last seen
// (AC3, AC4, E17, RT-W8, RT-W13).
func TestPresenceTwoTabsThenTheLastClosesRTW13(t *testing.T) {
	e := newSocketEnv(t)
	me, _ := e.run(t, e.owner, "tok7")
	e.sync(t, me)
	tab1, done1 := e.run(t, e.friend, "tok8")
	if p := presenceOf(t, me.next(t), "presence.online"); p.MemberID != "u8" {
		t.Fatalf("online %+v", p)
	}
	tab2, done2 := e.run(t, e.friend, "tok8")

	leave(t, tab1, done1)
	e.noGrace(t)
	me.nothingWritten(t)

	e.clock.Advance(time.Minute)
	closedAt := e.clock.Now()
	leave(t, tab2, done2)
	g := e.grace(t)
	if g.d != events.PresenceGrace {
		t.Fatalf("grace %v", g.d)
	}
	me.nothingWritten(t)
	e.clock.Advance(events.PresenceGrace)
	close(g.fire)
	p := presenceOf(t, me.next(t), "presence.offline")
	if p.MemberID != "u8" || p.LastSeenAt == nil || *p.LastSeenAt != bangkok(closedAt) {
		t.Fatalf("offline %+v, want last seen %s", p, bangkok(closedAt))
	}
	e.wantSaved(t, 8)
	if at, _ := e.presence.lastSeen(socketClub, 8); !at.Equal(closedAt) {
		t.Fatalf("stored %v, want %v", at, closedAt)
	}
	if snap := e.sync(t, me); snap["u8"].Online || *snap["u8"].LastSeenAt != bangkok(closedAt) {
		t.Fatalf("snapshot %+v", snap["u8"])
	}
}

// A connection that stops answering is dropped 30 s after its last pong and
// its member is offline at that moment, no grace on top (RT-W7, AC3).
func TestPresenceSilentConnectionIsOfflineWithin30SecondsRTW7(t *testing.T) {
	e := newSocketEnv(t)
	watcher := e.hub.Subscribe(socketClub, 7, "u7", "s-watch")
	defer watcher.Close()
	c, done := e.run(t, e.friend, "tok8")
	start := e.clock.Now()

	e.clock.Advance(20 * time.Second)
	e.heartbeat(t)
	c.pinged(t)
	deadline := e.timer(t)
	e.clock.Advance(deadline.d)
	deadline.fire <- time.Time{}
	wantClosed(t, c, done, -1)
	e.noGrace(t)

	var off events.PresenceChange
	for off.MemberID == "" {
		select {
		case ch := <-watcher.Presence():
			if !ch.Online {
				off = ch
			}
		case <-time.After(time.Second):
			t.Fatal("not offline")
		}
	}
	if off.MemberID != "u8" || off.LastSeenAt.Sub(start) > 30*time.Second {
		t.Fatalf("offline %+v, %v after the last pong", off, off.LastSeenAt.Sub(start))
	}
	e.wantSaved(t, 8)
}

// The 4401 close of an expired access token (about every 15 minutes) is
// followed by a reconnect: within the grace nobody sees a change and the
// last seen stays (task 039 note).
func TestPresenceReconnectAfterExpiredTokenIsNoChange(t *testing.T) {
	e := newSocketEnv(t)
	watcher := e.hub.Subscribe(socketClub, 7, "u7", "s-watch")
	defer watcher.Close()
	friend, done := e.run(t, e.friend, "tok8")
	friend.autoPong = true
	drain(watcher)

	e.sessions.set("tok8", nil) // the access token expired
	e.heartbeat(t)
	wantClosed(t, friend, done, usecase.SocketCloseSession)
	g := e.grace(t)
	e.sessions.set("tok8b", &e.friend) // refreshed
	e.run(t, e.friend, "tok8b")
	select {
	case <-g.stop:
	case <-time.After(time.Second):
		t.Fatal("grace not stopped by the reconnect")
	}
	if got := drain(watcher); len(got) != 0 {
		t.Fatalf("told %+v", got)
	}
	e.nothingSaved(t)
}

func drain(s *events.ClubSocketSubscription) []events.PresenceChange {
	var out []events.PresenceChange
	for {
		select {
		case c := <-s.Presence():
			out = append(out, c)
		default:
			return out
		}
	}
}

// A member removed while online drops out at once with no last seen; one
// found gone by a heartbeat likewise (RT-W9).
func TestPresenceRemovedMemberDropsOutWithoutLastSeenRTW9(t *testing.T) {
	e := newSocketEnv(t)
	me, _ := e.run(t, e.owner, "tok7")
	e.sync(t, me)
	_, done := e.run(t, e.friend, "tok8")
	presenceOf(t, me.next(t), "presence.online")

	e.clubs.setMember(socketClub, 8, false)
	e.access.PublishMembershipRevoked(events.MembershipRevoked{ClubID: socketClub, UserID: 8, Reason: events.RevokeRemoved})
	ended(t, done)
	if p := presenceOf(t, me.next(t), "presence.offline"); p.MemberID != "u8" || p.LastSeenAt != nil {
		t.Fatalf("offline %+v, want no last seen", p)
	}
	e.noGrace(t)
	e.nothingSaved(t)
	if snap := e.sync(t, me); len(snap) != 1 {
		t.Fatalf("snapshot %+v", snap)
	}
}

// A connection too far behind (its writes stuck while changes pile up) gets
// a fresh snapshot instead of the changes it missed.
func TestPresenceGapSendsAFreshSnapshot(t *testing.T) {
	e := newSocketEnv(t)
	me, _ := e.run(t, e.owner, "tok7")
	e.sync(t, me)
	// Nobody reads me.out: once its 64 slots are full my socket's writes
	// block, and the changes after that overflow its queue.
	for i := 0; i < 200; i++ {
		e.hub.Subscribe(socketClub, uint(100+i), "x", "s").CloseDead()
	}
	deadline := time.After(2 * time.Second)
	for {
		select {
		case raw := <-me.out:
			var m usecase.SocketMessage
			_ = json.Unmarshal(raw, &m)
			if m.Type == "presence.snapshot" {
				return
			}
		case <-deadline:
			t.Fatal("no fresh snapshot after the gap")
		}
	}
}

// The snapshot needs the database: when it is down the socket closes with
// 1011 and the client asks again after reconnecting.
func TestPresenceSnapshotFailureClosesWithInternalError(t *testing.T) {
	e := newSocketEnv(t)
	c, done := e.run(t, e.owner, "tok7")
	e.presence.mu.Lock()
	e.presence.fail = true
	e.presence.mu.Unlock()
	c.in <- []byte(`{"type":"presence.sync"}`)
	wantClosed(t, c, done, usecase.SocketCloseInternal)
}

// Shutdown stores the last seen of everyone still online before it returns,
// and tells nobody (every socket is closing).
func TestShutdownStoresLastSeenOfOnlineMembers(t *testing.T) {
	e := newSocketEnv(t)
	me, done := e.run(t, e.owner, "tok7")
	e.sync(t, me)
	e.uc.Shutdown(context.Background())
	wantClosed(t, me, done, usecase.SocketCloseGoingAway)
	if at, ok := e.presence.lastSeen(socketClub, 7); !ok || !at.Equal(e.clock.Now()) {
		t.Fatalf("last seen %v %v", at, ok)
	}
	me.nothingWritten(t)
}
