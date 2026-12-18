//go:build integration

package handler_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/coder/websocket"

	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/models"
)

// presenceGrace is the test server's grace before a closed last tab turns
// offline (10 s in production).
const presenceGrace = 300 * time.Millisecond

type presenceMsg struct {
	Members    []usecase.PresenceMember `json:"members"`
	MemberID   string                   `json:"memberId"`
	LastSeenAt *string                  `json:"lastSeenAt"`
}

func (w *wsConn) presence(t *testing.T, typ string) presenceMsg {
	t.Helper()
	m := w.next(t)
	if m.Type != typ {
		t.Fatalf("got %s %s, want %s", m.Type, m.Payload, typ)
	}
	var p presenceMsg
	if err := json.Unmarshal(m.Payload, &p); err != nil {
		t.Fatal(err)
	}
	return p
}

func (w *wsConn) syncPresence(t *testing.T) map[string]usecase.PresenceMember {
	t.Helper()
	w.send(t, usecase.SocketMessage{Type: "presence.sync"})
	out := map[string]usecase.PresenceMember{}
	for _, m := range w.presence(t, "presence.snapshot").Members {
		out[m.MemberID] = m
	}
	return out
}

func (w *wsConn) closeTab(t *testing.T) {
	t.Helper()
	if err := w.conn.Close(websocket.StatusGoingAway, "tab closed"); err != nil {
		t.Fatal(err)
	}
}

// lastSeenInDB waits for the friend's membership row to get a last seen.
func lastSeenInDB(t *testing.T, s *streamServer, clubID uint, userPublicID string) *time.Time {
	t.Helper()
	var row models.ClubMember
	for end := time.Now().Add(2 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		s.db.Where("club_id = ? AND user_id = (SELECT id FROM users WHERE public_id = ?)", clubID, userPublicID).
			Order("id DESC").Take(&row)
		if row.LastSeenAt != nil {
			break
		}
	}
	return row.LastSeenAt
}

// A friend opens the club in two tabs: one online, once. Closing a tab
// keeps them online; closing the last turns them offline after the grace,
// with the last seen stored on their membership (US-11.1 AC1, AC3, AC4, AC5,
// E17, RT-W8, RT-W13).
func TestPresenceCountsTabsAsOneMemberAndStoresLastSeenRTW13(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	s.socketHub.SetPresenceTiming(presenceGrace, nil)
	owner, _ := signUpAs(t, s.srv, "มายด์")
	friend, _ := signUpAs(t, s.srv, "บอส")
	base, _ := newStreamClub(t, s, owner, friend)
	ownerID, friendID := myID(t, s, owner), myID(t, s, friend)
	clubID := clubDBID(t, s, base)

	me := openSocket(t, owner, base)
	snap := me.syncPresence(t)
	if len(snap) != 2 || !snap[ownerID].Online || snap[friendID].Online || snap[friendID].LastSeenAt != nil {
		t.Fatalf("snapshot = %+v", snap)
	}

	tab1, tab2 := openSocket(t, friend, base), openSocket(t, friend, base)
	if p := me.presence(t, "presence.online"); p.MemberID != friendID {
		t.Fatalf("online %+v", p)
	}
	me.alive(t) // and no second online for the second tab

	tab1.closeTab(t)
	time.Sleep(2 * presenceGrace)
	me.alive(t) // still online: no offline came
	if snap := me.syncPresence(t); !snap[friendID].Online {
		t.Fatal("closing one of two tabs turned the friend offline")
	}

	closing := time.Now()
	tab2.closeTab(t)
	p := me.presence(t, "presence.offline")
	if p.MemberID != friendID || p.LastSeenAt == nil {
		t.Fatalf("offline %+v", p)
	}
	if took := time.Since(closing); took < presenceGrace || took > 30*time.Second {
		t.Fatalf("offline after %v", took)
	}
	told, err := time.Parse(time.RFC3339, *p.LastSeenAt)
	if err != nil {
		t.Fatal(err)
	}
	stored := lastSeenInDB(t, s, clubID, friendID)
	if stored == nil || !stored.Truncate(time.Second).Equal(told) {
		t.Fatalf("stored last seen %v, told %v", stored, told)
	}
	if snap := me.syncPresence(t); snap[friendID].Online || *snap[friendID].LastSeenAt != *p.LastSeenAt {
		t.Fatalf("snapshot after = %+v", snap[friendID])
	}
}

// A member removed while online drops out of everyone's presence at once,
// with no last seen on the membership they lost (RT-W9).
func TestRemovedMemberLeavesThePresenceWithoutLastSeenRTW9(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	s.socketHub.SetPresenceTiming(presenceGrace, nil)
	owner, _ := signUpAs(t, s.srv, "มายด์")
	friend, _ := signUpAs(t, s.srv, "บอส")
	base, _ := newStreamClub(t, s, owner, friend)
	friendID := myID(t, s, friend)
	clubID := clubDBID(t, s, base)
	me := openSocket(t, owner, base)
	me.syncPresence(t)
	tab := openSocket(t, friend, base)
	me.presence(t, "presence.online")

	if st, code := send(t, owner, http.MethodDelete, base+"/members/"+friendID+"?resetInvite=true", "", nil, nil); st != 200 {
		t.Fatalf("remove: %d %s", st, code)
	}
	tab.closedWith(t, 4404, 2*time.Second)
	if p := me.presence(t, "presence.offline"); p.MemberID != friendID || p.LastSeenAt != nil {
		t.Fatalf("offline %+v, want no last seen", p)
	}
	time.Sleep(2 * presenceGrace)
	var row models.ClubMember
	s.db.Where("club_id = ? AND user_id = (SELECT id FROM users WHERE public_id = ?)", clubID, friendID).Take(&row)
	if row.LeftAt == nil || row.LastSeenAt != nil {
		t.Fatalf("removed member's row = %+v", row)
	}
	if snap := me.syncPresence(t); len(snap) != 1 {
		t.Fatalf("snapshot = %+v", snap)
	}
}

// The web client's plain GET probe (426) passes every check but never
// becomes a WebSocket: nobody sees the member online and no last seen is
// written (task 042 review).
func TestPlainGetProbeShowsNobodyOnline(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	s.socketHub.SetPresenceTiming(presenceGrace, nil)
	owner, _ := signUpAs(t, s.srv, "มายด์")
	friend, _ := signUpAs(t, s.srv, "บอส")
	base, _ := newStreamClub(t, s, owner, friend)
	friendID := myID(t, s, friend)
	clubID := clubDBID(t, s, base)
	me := openSocket(t, owner, base)
	me.syncPresence(t)

	if st, _ := send(t, friend, http.MethodGet, base+"/ws", "", nil, nil); st != http.StatusUpgradeRequired {
		t.Fatalf("probe: %d, want 426", st)
	}
	time.Sleep(2 * presenceGrace)
	me.alive(t) // no presence.online / offline came first
	var row models.ClubMember
	s.db.Where("club_id = ? AND user_id = (SELECT id FROM users WHERE public_id = ?)", clubID, friendID).Take(&row)
	if row.LastSeenAt != nil {
		t.Fatalf("probe wrote last seen %v", row.LastSeenAt)
	}
	if snap := me.syncPresence(t); snap[friendID].Online || snap[friendID].LastSeenAt != nil {
		t.Fatalf("snapshot = %+v", snap[friendID])
	}
}
