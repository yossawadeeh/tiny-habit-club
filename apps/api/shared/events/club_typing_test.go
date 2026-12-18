package events

import (
	"testing"
	"time"

	"tiny-habit-club/api/shared/utils"
)

func typingHub() (*ClubSocketHub, *utils.FixedClock) {
	clock := &utils.FixedClock{T: time.Date(2026, 11, 25, 13, 0, 0, 0, time.UTC)}
	return NewClubSocketHub(NewSessionRevocations(), NewClubAccess(), clock), clock
}

func gotTyping(s *ClubSocketSubscription) (TypingEvent, bool) {
	select {
	case e := <-s.Typing():
		return e, true
	default:
		return TypingEvent{}, false
	}
}

// One typing per 3 s per member of a club, whichever connection it comes
// from; the 3 s start at the one that went out (RT-W12).
func TestTypingAllowedOncePerIntervalPerMember(t *testing.T) {
	h, clock := typingHub()
	tab1, tab2 := h.Subscribe(1, 7, "u7", "s7"), h.Subscribe(1, 7, "u7", "s7b")
	other, otherClub := h.Subscribe(1, 8, "u8", "s8"), h.Subscribe(2, 7, "u7", "s7")
	// Asking doesn't use the slot; publishing does.
	if !tab1.TypingDue() || !tab1.TypingDue() {
		t.Fatal("asking used up the slot")
	}
	if !tab1.PublishTyping() || tab1.PublishTyping() || tab2.PublishTyping() || tab2.TypingDue() {
		t.Fatal("the member may type once, from any tab")
	}
	if !other.PublishTyping() || !otherClub.PublishTyping() {
		t.Fatal("another member, and another club, have their own")
	}
	clock.Advance(TypingInterval - time.Millisecond)
	if tab2.TypingDue() || tab2.PublishTyping() {
		t.Fatal("allowed before the interval passed")
	}
	clock.Advance(time.Millisecond)
	if !tab2.TypingDue() || !tab2.PublishTyping() {
		t.Fatal("not allowed after the interval")
	}
}

func TestTypingGoesToOtherMembersOnlyAndNeverBlocks(t *testing.T) {
	h, _ := typingHub()
	tab1, tab2 := h.Subscribe(1, 7, "u7", "s7"), h.Subscribe(1, 7, "u7", "s7b")
	friend, otherClub := h.Subscribe(1, 8, "u8", "s8"), h.Subscribe(2, 8, "u8", "s8")
	tab1.PublishTyping()
	if e, ok := gotTyping(friend); !ok || e.MemberID != "u7" {
		t.Fatalf("friend got %+v %v", e, ok)
	}
	for _, s := range []*ClubSocketSubscription{tab1, tab2, otherClub} {
		if _, ok := gotTyping(s); ok {
			t.Fatal("typing went to the typer or another club")
		}
	}
	// A friend that never reads loses typing instead of holding the typer up.
	for i := 0; i < typingBuffer*3; i++ {
		tab1.PublishTyping()
	}
}

func TestClosedConnectionNeitherSendsNorHearsTyping(t *testing.T) {
	h, _ := typingHub()
	typer, friend := h.Subscribe(1, 7, "u7", "s7"), h.Subscribe(1, 8, "u8", "s8")
	friend.Close()
	typer.PublishTyping()
	if _, ok := gotTyping(friend); ok {
		t.Fatal("a closed connection got typing")
	}
	typer.Close()
	if typer.TypingDue() || typer.PublishTyping() {
		t.Fatal("a closed connection may not type")
	}
	live := h.Subscribe(1, 9, "u9", "s9")
	typer.PublishTyping()
	if _, ok := gotTyping(live); ok {
		t.Fatal("a closed connection's typing went out")
	}
}

func TestTypingLimitIsForgottenWithTheClubOrTheMember(t *testing.T) {
	h, _ := typingHub()
	s, friend := h.Subscribe(1, 7, "u7", "s7"), h.Subscribe(1, 8, "u8", "s8")
	s.PublishTyping()
	friend.PublishTyping()
	friend.ClearTyping()
	h.mu.Lock()
	if _, ok := h.typingAt[1][8]; ok {
		t.Fatal("ClearTyping kept the member")
	}
	h.mu.Unlock()
	s.Close()
	friend.Close()
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.typingAt) != 0 {
		t.Fatalf("typing limits left behind: %v", h.typingAt)
	}
}
