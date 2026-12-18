//go:build integration

package handler_test

import (
	"encoding/json"
	"testing"
	"time"

	"tiny-habit-club/api/internal/usecase"
)

func typingFrom(t *testing.T, m usecase.SocketMessage) string {
	t.Helper()
	var p struct {
		MemberID string `json:"memberId"`
	}
	if err := json.Unmarshal(m.Payload, &p); err != nil {
		t.Fatal(err)
	}
	return p.MemberID
}

func (w *wsConn) typing(t *testing.T) {
	t.Helper()
	w.send(t, usecase.SocketMessage{Type: usecase.SocketChatTyping})
}

// Over a real socket and database: typing reaches the other member only, a
// burst gets through once (RT-W12), nothing is stored, a connection that
// opens later is told nothing (AC10).
func TestTypingIsRelayedLimitedAndNeverStoredRTW12(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	owner, _ := signUpAs(t, s.srv, "มายด์")
	friend, _ := signUpAs(t, s.srv, "บอส")
	base, _ := newStreamClub(t, s, owner, friend)
	ownerID := myID(t, s, owner)

	typer := chatSocket(t, owner, base, 0)
	mate := chatSocket(t, friend, base, 0)
	for i := 0; i < 10; i++ {
		typer.typing(t)
	}
	m := mate.next(t)
	if m.Type != usecase.SocketChatTyping || typingFrom(t, m) != ownerID {
		t.Fatalf("got %s %s, want chat.typing from %s", m.Type, m.Payload, ownerID)
	}
	mate.quiet(t)  // the rest of the burst was dropped
	typer.quiet(t) // and the typer heard nothing of their own
	if n := chatRows(t, s, base); n != 0 {
		t.Fatalf("%d chat rows stored for typing", n)
	}

	late := chatSocket(t, friend, base, 0)
	late.quiet(t) // not replayed
}
