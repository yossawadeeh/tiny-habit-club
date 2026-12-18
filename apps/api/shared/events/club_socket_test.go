package events

import (
	"testing"

	"tiny-habit-club/api/shared/utils"
)

func socketHub() (*ClubSocketHub, *SessionRevocations, *ClubAccess) {
	revocations, access := NewSessionRevocations(), NewClubAccess()
	return NewClubSocketHub(revocations, access, &utils.FixedClock{}), revocations, access
}

func isClosed(s *ClubSocketSubscription) bool {
	select {
	case <-s.Closed():
		return true
	default:
		return false
	}
}

// Leaving or being removed closes every connection of that member to that
// club (all tabs, E17), with the reason; others stay open (RT-W9).
func TestSocketHubClosesTheMembersConnectionsOfThatClub(t *testing.T) {
	h, _, access := socketHub()
	tab1, tab2 := h.Subscribe(1, 7, "u7", "s7"), h.Subscribe(1, 7, "u7", "s7b")
	otherClub, otherMember := h.Subscribe(2, 7, "u7", "s7"), h.Subscribe(1, 8, "u8", "s8")

	access.PublishMembershipRevoked(MembershipRevoked{ClubID: 1, UserID: 7, Reason: RevokeRemoved})
	for _, s := range []*ClubSocketSubscription{tab1, tab2} {
		if !isClosed(s) {
			t.Fatal("member's connection still open")
		}
		if c, ok := s.Cause().(MembershipRevoked); !ok || c.Reason != RevokeRemoved {
			t.Fatalf("cause = %#v", s.Cause())
		}
	}
	for _, s := range []*ClubSocketSubscription{otherClub, otherMember} {
		if isClosed(s) {
			t.Fatal("unrelated connection closed")
		}
	}
	if n := h.Connections(1); n != 1 {
		t.Fatalf("club 1 has %d connections, want 1", n)
	}
}

func TestSocketHubClosesEveryConnectionOfADeletedClub(t *testing.T) {
	h, _, access := socketHub()
	a, b, other := h.Subscribe(1, 7, "u7", "s7"), h.Subscribe(1, 8, "u8", "s8"), h.Subscribe(2, 8, "u8", "s8")
	access.PublishClubDeleted(ClubDeleted{ClubID: 1})
	for _, s := range []*ClubSocketSubscription{a, b} {
		if _, ok := s.Cause().(ClubDeleted); !ok || !isClosed(s) {
			t.Fatalf("cause = %#v", s.Cause())
		}
	}
	if isClosed(other) || h.Connections(1) != 0 {
		t.Fatal("wrong connections closed")
	}
}

// Logout or password change closes the session's connections in every club;
// another session of the same user stays (US-1.2 AC4, E17).
func TestSocketHubClosesRevokedSessions(t *testing.T) {
	h, revocations, _ := socketHub()
	a, b, phone := h.Subscribe(1, 7, "u7", "s7"), h.Subscribe(2, 7, "u7", "s7"), h.Subscribe(1, 7, "u7", "phone")
	revocations.Publish(SessionsRevoked{UserPublicID: "u7", SessionPublicIDs: []string{"s7"}})
	for _, s := range []*ClubSocketSubscription{a, b} {
		if _, ok := s.Cause().(SessionsRevoked); !ok || !isClosed(s) {
			t.Fatalf("cause = %#v", s.Cause())
		}
	}
	if isClosed(phone) {
		t.Fatal("other session closed")
	}
}

// CloseAll ends everything, and a connection that arrives after it is closed
// at once so it can't hold up the graceful shutdown.
func TestSocketHubCloseAllRefusesNewConnections(t *testing.T) {
	h, _, _ := socketHub()
	a := h.Subscribe(1, 7, "u7", "s7")
	h.CloseAll()
	late := h.Subscribe(1, 8, "u8", "s8")
	for _, s := range []*ClubSocketSubscription{a, late} {
		if _, ok := s.Cause().(ServerStopping); !ok || !isClosed(s) {
			t.Fatalf("cause = %#v", s.Cause())
		}
	}
	if h.Connections(1) != 0 {
		t.Fatal("connections left after CloseAll")
	}
}

// The first reason wins and Close is safe to repeat; Cause is nil while open
// and for a plain Close.
func TestSocketSubscriptionFirstCloseWins(t *testing.T) {
	h, _, access := socketHub()
	s := h.Subscribe(1, 7, "u7", "s7")
	if s.Cause() != nil {
		t.Fatal("cause while open")
	}
	access.PublishClubDeleted(ClubDeleted{ClubID: 1})
	s.Close()
	access.PublishMembershipRevoked(MembershipRevoked{ClubID: 1, UserID: 7, Reason: RevokeLeft})
	if _, ok := s.Cause().(ClubDeleted); !ok {
		t.Fatalf("cause = %#v", s.Cause())
	}
	plain := h.Subscribe(1, 7, "u7", "s7")
	plain.Close()
	plain.Close()
	if plain.Cause() != nil || !isClosed(plain) {
		t.Fatal("plain close")
	}
}

// A chat message goes to every open connection of its club only; one that is
// too far behind is told on ChatGap instead of holding up the sender (task 040).
func TestSocketHubPublishesChatToTheClubWithoutWaiting(t *testing.T) {
	h, _, _ := socketHub()
	a, b, other := h.Subscribe(1, 7, "u7", "s7"), h.Subscribe(1, 8, "u8", "s8"), h.Subscribe(2, 7, "u7", "s7")
	h.PublishChat(ChatMessage{ClubID: 1, Seq: 1, Data: []byte(`{}`)})
	for _, s := range []*ClubSocketSubscription{a, b} {
		if m := <-s.Chat(); m.Seq != 1 {
			t.Fatalf("got seq %d", m.Seq)
		}
	}
	if len(other.Chat()) != 0 {
		t.Fatal("another club's connection got the message")
	}
	for i := 0; i < chatBuffer+5; i++ { // nobody reads a
		h.PublishChat(ChatMessage{ClubID: 1, Seq: int64(i + 2)})
	}
	if len(a.Chat()) != chatBuffer || len(a.ChatGap()) != 1 {
		t.Fatalf("buffered %d, gap %d", len(a.Chat()), len(a.ChatGap()))
	}
	a.Close()
	h.PublishChat(ChatMessage{ClubID: 1, Seq: 99}) // a closed one is left out
}
