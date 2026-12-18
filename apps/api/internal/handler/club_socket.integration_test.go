//go:build integration

package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/shared/utils"
)

// wsConn is a client's club WebSocket, read in the background (which also
// answers the server's pings), or the refusal it got before the upgrade.
type wsConn struct {
	conn   *websocket.Conn
	status int // HTTP status when refused
	body   string
	msgs   chan usecase.SocketMessage
	ended  chan struct{}
	err    error // why reading stopped, once ended
}

func socketURL(base string) string { return "ws" + strings.TrimPrefix(base, "http") + "/ws" }

// dialSocket opens the club's socket as c (its cookies) without reading yet.
func dialSocket(t *testing.T, c *http.Client, base string, header http.Header) *wsConn {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, res, err := websocket.Dial(ctx, socketURL(base), &websocket.DialOptions{HTTPClient: c, HTTPHeader: header})
	if err != nil {
		if res == nil {
			t.Fatalf("dial: %v", err)
		}
		b, _ := io.ReadAll(res.Body)
		return &wsConn{status: res.StatusCode, body: string(b)}
	}
	t.Cleanup(func() { _ = conn.CloseNow() })
	return &wsConn{conn: conn, status: res.StatusCode, msgs: make(chan usecase.SocketMessage, 64), ended: make(chan struct{})}
}

// openSocket dials and starts reading.
func openSocket(t *testing.T, c *http.Client, base string) *wsConn {
	t.Helper()
	w := dialSocket(t, c, base, nil)
	if w.conn == nil {
		t.Fatalf("socket refused: %d %s", w.status, w.body)
	}
	w.read()
	return w
}

func (w *wsConn) read() {
	go func() {
		defer close(w.ended)
		for {
			_, data, err := w.conn.Read(context.Background())
			if err != nil {
				w.err = err
				return
			}
			var m usecase.SocketMessage
			if json.Unmarshal(data, &m) == nil {
				w.msgs <- m
			}
		}
	}()
}

func (w *wsConn) next(t *testing.T) usecase.SocketMessage {
	t.Helper()
	select {
	case m := <-w.msgs:
		return m
	case <-time.After(2 * time.Second):
		t.Fatal("no message within 2 seconds")
		return usecase.SocketMessage{}
	}
}

func (w *wsConn) send(t *testing.T, m usecase.SocketMessage) {
	t.Helper()
	data, _ := json.Marshal(m)
	if err := w.conn.Write(context.Background(), websocket.MessageText, data); err != nil {
		t.Fatal(err)
	}
}

// alive: a ping from the client still gets its pong.
func (w *wsConn) alive(t *testing.T) {
	t.Helper()
	w.send(t, usecase.SocketMessage{Type: "ping", ID: "alive"})
	if m := w.next(t); m.Type != "pong" || m.ID != "alive" {
		t.Fatalf("got %+v, want pong", m)
	}
}

// closedWith waits for the server to close the socket with code.
func (w *wsConn) closedWith(t *testing.T, code websocket.StatusCode, within time.Duration) {
	t.Helper()
	select {
	case <-w.ended:
	case <-time.After(within):
		t.Fatalf("socket still open after %v", within)
	}
	if got := websocket.CloseStatus(w.err); got != code {
		t.Fatalf("closed with %d (%v), want %d", got, w.err, code)
	}
}

func clubDBID(t *testing.T, s *streamServer, base string) uint {
	t.Helper()
	var c models.Club
	if err := s.db.Where("public_id = ?", base[strings.LastIndex(base, "/")+1:]).First(&c).Error; err != nil {
		t.Fatal(err)
	}
	return c.ID
}

// Members only, checked before the upgrade: an outsider gets the same 404 as
// a missing club with nothing about it, no login 401, a forced password
// change 403, another site's page 403. A plain GET of a member gets 426: the
// web client asks that way why a connection was refused (E12, RT-W1).
func TestOnlyActiveMembersCanOpenTheSocketE12RTW1(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	owner, _ := signUpAs(t, s.srv, "มายด์")
	outsider, _ := signUpAs(t, s.srv, "คนนอก")
	forced, forcedEmail := signUpAs(t, s.srv, "ลืมรหัส")
	base, name := newStreamClub(t, s, owner, forced)

	openSocket(t, owner, base).alive(t)

	out := dialSocket(t, outsider, base, nil)
	if out.status != http.StatusNotFound || !strings.Contains(out.body, "CLUB_NOT_FOUND") || strings.Contains(out.body, name) {
		t.Fatalf("outsider: %d %s", out.status, out.body)
	}
	missing := dialSocket(t, owner, s.srv.URL+"/api/clubs/no-such-club", nil)
	if missing.status != http.StatusNotFound || missing.body != out.body {
		t.Fatalf("missing club answers differently: %d %s vs %s", missing.status, missing.body, out.body)
	}
	if guest := dialSocket(t, &http.Client{}, base, nil); guest.status != http.StatusUnauthorized || strings.Contains(guest.body, name) {
		t.Fatalf("guest: %d %s", guest.status, guest.body)
	}
	s.db.Model(&models.User{}).Where("email = ?", forcedEmail).Update("must_change_password", true)
	if f := dialSocket(t, forced, base, nil); f.status != http.StatusForbidden || !strings.Contains(f.body, "PASSWORD_CHANGE_REQUIRED") {
		t.Fatalf("must change password: %d %s", f.status, f.body)
	}
	evil := dialSocket(t, owner, base, http.Header{"Origin": {"https://evil.example"}})
	if evil.status != http.StatusForbidden || !strings.Contains(evil.body, "ORIGIN_NOT_ALLOWED") {
		t.Fatalf("foreign origin: %d %s", evil.status, evil.body)
	}
	same := dialSocket(t, owner, base, http.Header{"Origin": {s.srv.URL}})
	if same.conn == nil {
		t.Fatalf("same origin refused: %d %s", same.status, same.body)
	}
	if st, _ := send(t, owner, http.MethodGet, base+"/ws", "", nil, nil); st != http.StatusUpgradeRequired {
		t.Fatalf("plain GET: %d, want 426", st)
	}
	if st, _ := send(t, outsider, http.MethodGet, base+"/ws", "", nil, nil); st != http.StatusNotFound {
		t.Fatalf("outsider's plain GET: %d, want 404", st)
	}
}

// Two tabs of a member, then the member leaves (or is removed): both get
// access.revoked and close within 2 seconds; the owner's socket stays; a
// reconnect gets 404 (RT-W9, E5, E17, task AC).
func TestLeavingOrBeingRemovedClosesEverySocketOfTheMemberRTW9(t *testing.T) {
	for _, tc := range []struct {
		reason string
		end    func(t *testing.T, s *streamServer, owner, friend *http.Client, base string)
	}{
		{"left", func(t *testing.T, _ *streamServer, _, friend *http.Client, base string) {
			if st, code := send(t, friend, http.MethodPost, base+"/leave", "", nil, nil); st != 200 {
				t.Fatalf("leave: %d %s", st, code)
			}
		}},
		{"removed", func(t *testing.T, s *streamServer, owner, friend *http.Client, base string) {
			if st, code := send(t, owner, http.MethodDelete, base+"/members/"+myID(t, s, friend)+"?resetInvite=true",
				"", nil, nil); st != 200 {
				t.Fatalf("remove: %d %s", st, code)
			}
		}},
	} {
		t.Run(tc.reason, func(t *testing.T) {
			s := newStreamServer(t, 25*time.Second)
			owner, _ := signUpAs(t, s.srv, "มายด์")
			friend, _ := signUpAs(t, s.srv, "บอส")
			base, _ := newStreamClub(t, s, owner, friend)
			tab1, tab2, ownerTab := openSocket(t, friend, base), openSocket(t, friend, base), openSocket(t, owner, base)
			for _, w := range []*wsConn{tab1, tab2, ownerTab} {
				w.alive(t)
			}

			start := time.Now()
			tc.end(t, s, owner, friend, base)
			for _, w := range []*wsConn{tab1, tab2} {
				m := w.next(t)
				var p struct {
					Reason string `json:"reason"`
				}
				if m.Type != "access.revoked" || json.Unmarshal(m.Payload, &p) != nil || p.Reason != tc.reason {
					t.Fatalf("got %+v", m)
				}
				w.closedWith(t, 4404, revokeWithin-time.Since(start))
			}
			ownerTab.alive(t)
			if again := dialSocket(t, friend, base, nil); again.status != http.StatusNotFound {
				t.Fatalf("reconnect: %d %s", again.status, again.body)
			}
		})
	}
}

// Deleting the club: every member's socket gets club.deleted and closes
// within 2 seconds; reconnecting gets 404 (RT-W9, US-5.3 AC3, E6).
func TestDeletingTheClubClosesEverySocketRTW9(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	owner, _ := signUpAs(t, s.srv, "มายด์")
	friend, _ := signUpAs(t, s.srv, "บอส")
	base, name := newStreamClub(t, s, owner, friend)
	ownerTab, friendTab := openSocket(t, owner, base), openSocket(t, friend, base)
	ownerTab.alive(t)
	friendTab.alive(t)

	start := time.Now()
	if st, code := send(t, owner, http.MethodDelete, base, "application/json",
		strings.NewReader(`{"name":"`+name+`"}`), nil); st != 200 {
		t.Fatalf("delete: %d %s", st, code)
	}
	for _, w := range []*wsConn{ownerTab, friendTab} {
		if m := w.next(t); m.Type != "club.deleted" {
			t.Fatalf("got %+v", m)
		}
		w.closedWith(t, 4404, revokeWithin-time.Since(start))
	}
	for _, c := range []*http.Client{owner, friend} {
		if again := dialSocket(t, c, base, nil); again.status != http.StatusNotFound {
			t.Fatalf("reconnect: %d %s", again.status, again.body)
		}
	}
}

// Logout closes that session's sockets (all tabs) at once with 4401; another
// device stays; reconnecting gets 401 (RT-W9, US-1.2 AC4, E17).
func TestLogoutClosesTheSessionsSocketsRTW9(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	owner, email := signUpAs(t, s.srv, "มายด์")
	phone := loginClient(t, s.srv, "/api/auth/login", `{"email":"`+email+`","password":"password1"}`)
	base, _ := newStreamClub(t, s, owner, nil)
	tab1, tab2, other := openSocket(t, owner, base), openSocket(t, owner, base), openSocket(t, phone, base)
	for _, w := range []*wsConn{tab1, tab2, other} {
		w.alive(t)
	}

	res, err := owner.Post(s.srv.URL+"/api/auth/logout", "application/json", nil)
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("logout: %v %v", res.StatusCode, err)
	}
	res.Body.Close()
	tab1.closedWith(t, 4401, 2*time.Second)
	tab2.closedWith(t, 4401, 2*time.Second)
	other.alive(t)
	if again := dialSocket(t, owner, base, nil); again.status != http.StatusUnauthorized {
		t.Fatalf("socket after logout: %d", again.status)
	}
}

// The admin reset CLI (task 043) changes the database from another process:
// the socket sees it at its next heartbeat and closes with 4401 (the client's
// refresh then fails: Login). Until then pings keep it open well past the
// server's ReadTimeout (RT-W7, RT-W10).
func TestAdminResetClosesTheSocketAtTheNextHeartbeatRTW10(t *testing.T) {
	s := newStreamServer(t, 100*time.Millisecond)
	owner, email := signUpAs(t, s.srv, "มายด์")
	base, _ := newStreamClub(t, s, owner, nil)
	w := openSocket(t, owner, base)
	time.Sleep(time.Second) // ten heartbeats, three ReadTimeouts
	w.alive(t)

	if _, err := usecase.NewAdminUsecase(s.users, utils.NewSystemClock()).ResetPassword(context.Background(), email); err != nil {
		t.Fatal(err)
	}
	w.closedWith(t, 4401, time.Second)
}

// A client that stops answering pings is dropped (heartbeat 100 ms here, so
// within 150 ms; 30 s in production, RT-W7) and leaves the hub.
func TestSocketWithoutPongsIsDroppedRTW7(t *testing.T) {
	s := newStreamServer(t, 100*time.Millisecond)
	owner, _ := signUpAs(t, s.srv, "มายด์")
	base, _ := newStreamClub(t, s, owner, nil)
	clubID := clubDBID(t, s, base)
	w := dialSocket(t, owner, base, nil) // never reads, so never answers a ping
	if w.conn == nil {
		t.Fatalf("refused: %d %s", w.status, w.body)
	}
	deadline := time.Now().Add(2 * time.Second)
	for s.socketHub.Connections(clubID) != 0 {
		if time.Now().After(deadline) {
			t.Fatal("silent socket still connected")
		}
		time.Sleep(20 * time.Millisecond)
	}
	w.read()
	select {
	case <-w.ended:
	case <-time.After(time.Second):
		t.Fatal("connection still open")
	}
	if code := websocket.CloseStatus(w.err); code != -1 {
		t.Fatalf("dropped with close code %d, want none", code)
	}
}

// Shutdown closes every socket with 1001 (reconnect later) and refuses new
// ones the same way, so the server can stop.
func TestShutdownClosesEverySocketGoingAway(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	owner, _ := signUpAs(t, s.srv, "มายด์")
	base, _ := newStreamClub(t, s, owner, nil)
	w := openSocket(t, owner, base)
	w.alive(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	s.sockets.Shutdown(ctx)
	w.closedWith(t, websocket.StatusGoingAway, time.Second)
	late := openSocket(t, owner, base)
	late.closedWith(t, websocket.StatusGoingAway, time.Second)
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		t.Fatal("Shutdown waited out its deadline")
	}
}
