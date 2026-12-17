package events_test

import (
	"testing"

	"tiny-habit-club/api/shared/events"
)

// A member who leaves or is removed loses every stream of that club, in
// every tab and device, at once; their streams of other clubs and other
// members' streams stay (US-5.1 AC3, US-5.2 AC2, RT-S5, task 049).
func TestMembershipRevokedClosesThatMembersStreamsOfTheClubUS51AC3(t *testing.T) {
	access := events.NewClubAccess()
	hub := events.NewClubStreamHub(events.NewSessionRevocations(), access)
	tab1 := hub.Subscribe(1, 8, "s-boss")
	tab2 := hub.Subscribe(1, 8, "s-boss-phone")
	otherClub := hub.Subscribe(2, 8, "s-boss")
	friend := hub.Subscribe(1, 7, "s-mind")

	access.PublishMembershipRevoked(events.MembershipRevoked{ClubID: 1, UserID: 8, Reason: events.RevokeRemoved})
	for _, s := range []*events.ClubSubscription{tab1, tab2} {
		if !isClosed(s) {
			t.Fatal("a stream of the removed member is still open")
		}
		got, ok := s.Cause().(events.MembershipRevoked)
		if !ok || got.Reason != events.RevokeRemoved || got.ClubID != 1 || got.UserID != 8 {
			t.Fatalf("cause = %#v", s.Cause())
		}
	}
	if isClosed(otherClub) || isClosed(friend) {
		t.Fatal("a stream that keeps its access was closed")
	}
}

// Deleting a club closes every stream of that club with ClubDeleted as the
// cause (US-5.3 AC3, E6); other clubs' streams stay.
func TestClubDeletedClosesEveryStreamOfTheClubUS53AC3(t *testing.T) {
	access := events.NewClubAccess()
	hub := events.NewClubStreamHub(events.NewSessionRevocations(), access)
	owner := hub.Subscribe(1, 7, "s-mind")
	friend := hub.Subscribe(1, 8, "s-boss")
	other := hub.Subscribe(2, 8, "s-boss")

	access.PublishClubDeleted(events.ClubDeleted{ClubID: 1})
	for _, s := range []*events.ClubSubscription{owner, friend} {
		if !isClosed(s) {
			t.Fatal("a stream of the deleted club is still open")
		}
		if got, ok := s.Cause().(events.ClubDeleted); !ok || got.ClubID != 1 {
			t.Fatalf("cause = %#v", s.Cause())
		}
	}
	if isClosed(other) {
		t.Fatal("another club's stream was closed")
	}
}

// Closing for any other reason leaves no cause; the first cause wins.
func TestCauseIsNilForAPlainCloseAndTheFirstCauseWins(t *testing.T) {
	access := events.NewClubAccess()
	hub := events.NewClubStreamHub(events.NewSessionRevocations(), access)
	plain := hub.Subscribe(1, 8, "s")
	plain.Close()
	if plain.Cause() != nil {
		t.Fatalf("cause = %#v", plain.Cause())
	}
	s := hub.Subscribe(1, 8, "s")
	access.PublishMembershipRevoked(events.MembershipRevoked{ClubID: 1, UserID: 8, Reason: events.RevokeLeft})
	access.PublishClubDeleted(events.ClubDeleted{ClubID: 1})
	if _, ok := s.Cause().(events.MembershipRevoked); !ok {
		t.Fatalf("cause = %#v", s.Cause())
	}
}

// A second subscriber (the WebSocket hub of task 039) hears the same events.
func TestEverySubscriberHearsAccessEvents(t *testing.T) {
	access := events.NewClubAccess()
	var revoked []events.MembershipRevoked
	var deleted []events.ClubDeleted
	access.OnMembershipRevoked(func(ev events.MembershipRevoked) { revoked = append(revoked, ev) })
	access.OnClubDeleted(func(ev events.ClubDeleted) { deleted = append(deleted, ev) })
	access.PublishMembershipRevoked(events.MembershipRevoked{ClubID: 3, UserID: 9, Reason: events.RevokeLeft})
	access.PublishClubDeleted(events.ClubDeleted{ClubID: 3})
	if len(revoked) != 1 || revoked[0].UserID != 9 || len(deleted) != 1 || deleted[0].ClubID != 3 {
		t.Fatalf("revoked %+v, deleted %+v", revoked, deleted)
	}
}
