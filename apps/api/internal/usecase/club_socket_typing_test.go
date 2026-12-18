package usecase_test

import (
	"testing"
	"time"

	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/shared/events"
	"tiny-habit-club/api/shared/utils"
)

func typing(t *testing.T, c *fakeConn) {
	t.Helper()
	c.send(t, usecase.SocketChatTyping, "", nil)
}

// wantTyping reads the next message and checks it says memberID is typing.
func wantTyping(t *testing.T, c *fakeConn, memberID string) {
	t.Helper()
	m := c.next(t)
	if m.Type != usecase.SocketChatTyping || payloadOf(t, m)["memberId"] != memberID {
		t.Fatalf("got %s %s, want chat.typing from %s", m.Type, m.Payload, memberID)
	}
}

func (e *socketEnv) third(t *testing.T) utils.Principal {
	t.Helper()
	p := utils.Principal{UserID: 9, UserPublicID: "u9", SessionID: 90, SessionPublicID: "s9"}
	e.sessions.set("tok9", &p)
	e.clubs.setMember(socketClub, 9, true)
	return p
}

// Typing goes to the other members of the club, never to the typer: not to
// the connection it came from nor to the typer's other tabs (RT-W12, AC10).
func TestTypingReachesTheOthersButNotTheTyperRTW12(t *testing.T) {
	e := newSocketEnv(t)
	typer, _ := e.run(t, e.owner, "tok7")
	tab2, _ := e.run(t, e.owner, "tok7")
	friend, _ := e.run(t, e.friend, "tok8")
	other := e.third(t)
	third, _ := e.run(t, other, "tok9")

	typing(t, typer)
	wantTyping(t, friend, "u7")
	wantTyping(t, third, "u7")
	for _, c := range []*fakeConn{typer, tab2, friend, third} {
		settle(t, c)
		c.nothingWritten(t)
	}
}

// Typing is not chat: nothing is stored, it takes no seq, and a connection
// that opens or resumes later is told nothing of it (ephemeral).
func TestTypingIsNeverStoredOrReplayed(t *testing.T) {
	e := newSocketEnv(t)
	typer, _ := e.run(t, e.owner, "tok7")
	friend, _ := e.run(t, e.friend, "tok8")
	typing(t, typer)
	wantTyping(t, friend, "u7")
	if len(e.chat.msgs) != 0 {
		t.Fatal("typing was stored as a message")
	}

	late, _ := e.run(t, e.friend, "tok8")
	resume(t, late, 0)
	late.send(t, usecase.SocketPresenceSync, "", nil)
	if m := late.next(t); m.Type != usecase.SocketPresenceSnapshot {
		t.Fatalf("got %s", m.Type)
	}
	settle(t, late)
	late.nothingWritten(t)

	// The next message is seq 1, and arrives in order with the typing around it.
	resume(t, friend, 0)
	typer.send(t, usecase.SocketChatSend, "m-1", map[string]string{"body": "ไปวิ่งกัน"})
	if m := typer.next(t); m.Type != usecase.SocketChatAck {
		t.Fatalf("got %s", m.Type)
	}
	wantChat(t, friend, 1)
}

// At most one typing per 3 s per person goes out, whatever the tab it comes
// from (RT-W12): the rest is dropped without an answer.
func TestTypingIsLimitedToOnePer3SecondsPerPersonRTW12(t *testing.T) {
	e := newSocketEnv(t)
	tab1, _ := e.run(t, e.owner, "tok7")
	tab2, _ := e.run(t, e.owner, "tok7")
	friend, _ := e.run(t, e.friend, "tok8")

	for i := 0; i < 5; i++ {
		typing(t, tab1)
		typing(t, tab2)
	}
	wantTyping(t, friend, "u7")
	settle(t, tab1)
	settle(t, tab2)
	settle(t, friend)
	friend.nothingWritten(t)

	e.clock.Advance(2900 * time.Millisecond)
	typing(t, tab2)
	settle(t, friend)
	friend.nothingWritten(t)

	e.clock.Advance(100 * time.Millisecond)
	typing(t, tab2)
	wantTyping(t, friend, "u7")
	typing(t, tab1)
	settle(t, friend)
	friend.nothingWritten(t)
	tab1.nothingWritten(t)
	tab2.nothingWritten(t)
}

// Each person has their own limit: one's typing doesn't use up another's.
func TestTypingLimitIsPerPerson(t *testing.T) {
	e := newSocketEnv(t)
	owner, _ := e.run(t, e.owner, "tok7")
	friend, _ := e.run(t, e.friend, "tok8")
	typing(t, owner)
	typing(t, friend)
	wantTyping(t, friend, "u7")
	wantTyping(t, owner, "u8")
}

// Sending a message ends the typing, so the next one is passed on at once
// instead of waiting for the 3 s to pass.
func TestSendingAMessageResetsTheTypingLimit(t *testing.T) {
	e := newSocketEnv(t)
	owner, _ := e.run(t, e.owner, "tok7")
	friend, _ := e.run(t, e.friend, "tok8")
	typing(t, owner)
	wantTyping(t, friend, "u7")
	owner.send(t, usecase.SocketChatSend, "m-1", map[string]string{"body": "ไปวิ่งกัน"})
	if m := owner.next(t); m.Type != usecase.SocketChatAck {
		t.Fatalf("got %s", m.Type)
	}
	typing(t, owner)
	wantTyping(t, friend, "u7")
}

// The membership is checked again for every typing: a member who left (the
// connection is not closed yet) is ignored, and nobody is told (E5, RT-W2).
func TestTypingOfAMemberWhoLeftIsIgnored(t *testing.T) {
	e := newSocketEnv(t)
	leaver, _ := e.run(t, e.friend, "tok8")
	owner, _ := e.run(t, e.owner, "tok7")
	e.clubs.setMember(socketClub, 8, false)
	typing(t, leaver)
	settle(t, owner)
	settle(t, leaver)
	owner.nothingWritten(t)
	leaver.nothingWritten(t)
}

// A typing that was ignored (a leaver, or a check that failed) doesn't use up
// the member's slot: the next one that can be confirmed goes out at once.
func TestIgnoredTypingDoesNotUseUpTheSlot(t *testing.T) {
	e := newSocketEnv(t)
	typer, _ := e.run(t, e.friend, "tok8")
	owner, _ := e.run(t, e.owner, "tok7")

	e.clubs.set(func(f *socketClubs) { f.fail = true })
	typing(t, typer)
	settle(t, typer)
	e.clubs.set(func(f *socketClubs) { f.fail = false })
	e.clubs.setMember(socketClub, 8, false)
	typing(t, typer)
	settle(t, typer)
	owner.nothingWritten(t)

	e.clubs.setMember(socketClub, 8, true)
	typing(t, typer)
	wantTyping(t, owner, "u8")
}

// A failing database check means the typing is dropped, not sent on trust.
func TestTypingIsDroppedWhenTheMembershipCannotBeChecked(t *testing.T) {
	e := newSocketEnv(t)
	typer, _ := e.run(t, e.owner, "tok7")
	friend, _ := e.run(t, e.friend, "tok8")
	e.clubs.set(func(f *socketClubs) { f.fail = true })
	typing(t, typer)
	settle(t, typer)
	settle(t, friend)
	friend.nothingWritten(t)
	typer.nothingWritten(t)
}

// Someone removed from the club gets nothing more, typing included: the
// connection that lost access is written to only with its last message (RT-W9).
func TestARemovedMemberHearsNoMoreTyping(t *testing.T) {
	e := newSocketEnv(t)
	owner, _ := e.run(t, e.owner, "tok7")
	friend, done := e.run(t, e.friend, "tok8")
	e.clubs.setMember(socketClub, 8, false)
	e.access.PublishMembershipRevoked(events.MembershipRevoked{ClubID: socketClub, UserID: 8, Reason: events.RevokeRemoved})
	if m := friend.next(t); m.Type != "access.revoked" {
		t.Fatalf("got %s", m.Type)
	}
	wantClosed(t, friend, done, usecase.SocketCloseGone)
	typing(t, owner)
	settle(t, owner)
	friend.nothingWritten(t)
}

// Typing doesn't disturb the chat's order or its seqs, and it comes on its own
// (it is not ordered against messages: it is only a hint).
func TestTypingDoesNotDisturbChatOrder(t *testing.T) {
	e := newSocketEnv(t)
	typer, _ := e.run(t, e.owner, "tok7")
	friend, _ := e.run(t, e.friend, "tok8")
	resume(t, friend, 0)
	e.chat.store(1)
	e.chat.publish(e.chat.msgs[0])
	typing(t, typer)
	e.chat.store(1)
	e.chat.publish(e.chat.msgs[1])
	var seqs []string
	typed := 0
	for i := 0; i < 3; i++ {
		switch m := friend.next(t); m.Type {
		case usecase.SocketChatTyping:
			typed++
		case usecase.SocketChatMessage:
			seqs = append(seqs, m.ID)
		default:
			t.Fatalf("got %s", m.Type)
		}
	}
	if typed != 1 || len(seqs) != 2 || seqs[0] != "1" || seqs[1] != "2" {
		t.Fatalf("typing %d, seqs %v", typed, seqs)
	}
}
