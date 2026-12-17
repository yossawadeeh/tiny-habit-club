package events_test

import (
	"testing"
	"time"

	"tiny-habit-club/api/shared/events"
)

func recv(t *testing.T, s *events.ClubSubscription) events.ClubEvent {
	t.Helper()
	select {
	case ev := <-s.Events():
		return ev
	case <-time.After(time.Second):
		t.Fatal("no event")
		return events.ClubEvent{}
	}
}

func isClosed(s *events.ClubSubscription) bool {
	select {
	case <-s.Closed():
		return true
	default:
		return false
	}
}

func TestEveryStreamOfTheClubGetsTheEventE17(t *testing.T) {
	hub := events.NewClubStreamHub(events.NewSessionRevocations(), events.NewClubAccess())
	tab1 := hub.Subscribe(1, 1, "s-mind")
	tab2 := hub.Subscribe(1, 1, "s-mind") // a second tab of the same session
	friend := hub.Subscribe(1, 2, "s-boss")
	other := hub.Subscribe(2, 1, "s-mind") // another club

	hub.Publish(events.ClubEvent{ClubID: 1, Seq: 7, Type: "checkin.created"})
	for _, s := range []*events.ClubSubscription{tab1, tab2, friend} {
		if ev := recv(t, s); ev.Seq != 7 || ev.Type != "checkin.created" {
			t.Fatalf("got %+v", ev)
		}
	}
	select {
	case ev := <-other.Events():
		t.Fatalf("another club's stream got %+v", ev)
	default:
	}
}

func TestClosedSubscriptionGetsNothingMore(t *testing.T) {
	hub := events.NewClubStreamHub(events.NewSessionRevocations(), events.NewClubAccess())
	s := hub.Subscribe(1, 1, "s")
	s.Close()
	s.Close() // twice is fine
	hub.Publish(events.ClubEvent{ClubID: 1, Seq: 1})
	select {
	case ev := <-s.Events():
		t.Fatalf("got %+v after Close", ev)
	default:
	}
	if !isClosed(s) {
		t.Fatal("Closed() not closed")
	}
}

func TestRevokedSessionsStreamsCloseAtOnceUS12AC4(t *testing.T) {
	rev := events.NewSessionRevocations()
	hub := events.NewClubStreamHub(rev, events.NewClubAccess())
	logout := hub.Subscribe(1, 1, "s-old")
	otherClub := hub.Subscribe(2, 1, "s-old")
	kept := hub.Subscribe(1, 1, "s-current")

	rev.Publish(events.SessionsRevoked{UserPublicID: "u", SessionPublicIDs: []string{"s-old"}})
	if !isClosed(logout) || !isClosed(otherClub) {
		t.Fatal("streams of the revoked session still open")
	}
	if isClosed(kept) {
		t.Fatal("another session's stream was closed")
	}
}

func TestSlowStreamIsToldItLaggedInsteadOfBlockingThePublisher(t *testing.T) {
	hub := events.NewClubStreamHub(events.NewSessionRevocations(), events.NewClubAccess())
	slow := hub.Subscribe(1, 1, "s")
	done := make(chan struct{})
	go func() {
		for i := range int64(500) {
			hub.Publish(events.ClubEvent{ClubID: 1, Seq: i + 1})
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Publish blocked on a slow stream")
	}
	select {
	case <-slow.Lagged():
	default:
		t.Fatal("dropped events but Lagged() not signalled")
	}
}

func TestCloseAllEndsEveryStream(t *testing.T) {
	hub := events.NewClubStreamHub(events.NewSessionRevocations(), events.NewClubAccess())
	a, b := hub.Subscribe(1, 1, "a"), hub.Subscribe(2, 1, "b")
	hub.CloseAll()
	if !isClosed(a) || !isClosed(b) {
		t.Fatal("streams still open after CloseAll")
	}
}

func TestStreamsOpenedAfterCloseAllAreClosedAtOnce(t *testing.T) {
	hub := events.NewClubStreamHub(events.NewSessionRevocations(), events.NewClubAccess())
	hub.CloseAll()
	late := hub.Subscribe(1, 1, "s") // a quick reconnect while the server stops
	if !isClosed(late) {
		t.Fatal("a stream opened during shutdown stays open")
	}
	hub.Publish(events.ClubEvent{ClubID: 1, Seq: 1})
	select {
	case ev := <-late.Events():
		t.Fatalf("got %+v", ev)
	default:
	}
}
