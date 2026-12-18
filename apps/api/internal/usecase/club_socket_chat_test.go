package usecase_test

import (
	"encoding/json"
	"strconv"
	"testing"
	"time"

	"tiny-habit-club/api/internal/usecase"
)

func (c *fakeConn) send(t *testing.T, typ, id string, payload any) {
	t.Helper()
	m := usecase.SocketMessage{Type: typ, ID: id}
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		m.Payload = b
	}
	data, _ := json.Marshal(m)
	c.in <- data
}

func resume(t *testing.T, c *fakeConn, after int64) {
	t.Helper()
	c.send(t, usecase.SocketChatResume, "", map[string]int64{"afterSeq": after})
}

// wantChat reads the next messages and checks they are chat.message with
// these seqs, in this order.
func wantChat(t *testing.T, c *fakeConn, seqs ...int64) {
	t.Helper()
	for _, want := range seqs {
		m := c.next(t)
		if m.Type != usecase.SocketChatMessage || m.ID != strconv.FormatInt(want, 10) {
			t.Fatalf("got %s %s, want chat.message %d", m.Type, m.ID, want)
		}
		var msg usecase.ChatMessage
		if err := json.Unmarshal(m.Payload, &msg); err != nil || msg.Seq != want {
			t.Fatalf("payload %s (%v), want seq %d", m.Payload, err, want)
		}
	}
}

// settle: the client's ping is answered, so everything before it was handled.
func settle(t *testing.T, c *fakeConn) {
	t.Helper()
	c.send(t, usecase.SocketPing, "settle", nil)
	if m := c.next(t); m.Type != usecase.SocketPong || m.ID != "settle" {
		t.Fatalf("got %+v, want the pong", m)
	}
}

func seqs(from, to int64) []int64 {
	var out []int64
	for s := from; s <= to; s++ {
		out = append(out, s)
	}
	return out
}

// Nothing of the chat comes before chat.resume: the client first loads the
// history, then asks for what came after it (RT-W6).
func TestChatComesOnlyAfterResume(t *testing.T) {
	e := newSocketEnv(t)
	c, _ := e.run(t, e.owner, "tok7")
	e.chat.store(1)
	e.chat.publish(e.chat.msgs[0])
	settle(t, c)
	c.nothingWritten(t)
	resume(t, c, 0)
	wantChat(t, c, 1)
}

// Resume sends what was missed in order, then live ones, each once: a live
// message the resume already sent is skipped (E8, AC7).
func TestResumeSendsTheMissedThenLiveOnesOnceE8(t *testing.T) {
	e := newSocketEnv(t)
	c, _ := e.run(t, e.owner, "tok7")
	stored := e.chat.store(5)
	resume(t, c, 2)
	wantChat(t, c, 3, 4, 5)
	// The publishes of 4 and 5 arrive late: already sent.
	e.chat.publish(stored[3])
	e.chat.publish(stored[4])
	settle(t, c)
	c.nothingWritten(t)
	next := e.chat.store(1)[0]
	e.chat.publish(next)
	wantChat(t, c, 6)
}

// Two commits publish out of order (7 before 6): the socket reads the gap
// from the database and sends 6, 7 in order, once each (AC5).
func TestOutOfOrderPublishesGoOutInSeqOrderAC5(t *testing.T) {
	e := newSocketEnv(t)
	c, _ := e.run(t, e.owner, "tok7")
	e.chat.store(5)
	resume(t, c, 5)
	settle(t, c)
	late := e.chat.store(2) // 6 and 7
	e.chat.publish(late[1])
	wantChat(t, c, 6, 7)
	e.chat.publish(late[0])
	settle(t, c)
	c.nothingWritten(t)
}

// A connection that falls more than its buffer behind is told to catch up and
// still gets every message, in order.
func TestOverflowingTheBufferCatchesUpFromTheDatabase(t *testing.T) {
	e := newSocketEnv(t)
	c, _ := e.run(t, e.owner, "tok7")
	resume(t, c, 0)
	settle(t, c)
	// The socket is busy (blocked writing) while 100 are published.
	c.out = make(chan json.RawMessage) // unbuffered: each write waits for the test
	msgs := e.chat.store(100)
	for _, m := range msgs {
		e.chat.publish(m)
	}
	for _, want := range seqs(1, 100) {
		select {
		case raw := <-c.out:
			var m usecase.SocketMessage
			_ = json.Unmarshal(raw, &m)
			if m.Type != usecase.SocketChatMessage || m.ID != strconv.FormatInt(want, 10) {
				t.Fatalf("got %s %s, want chat.message %d", m.Type, m.ID, want)
			}
		case <-time.After(time.Second):
			t.Fatalf("message %d never came", want)
		}
	}
	if e.chat.readCount() == 0 {
		t.Fatal("never read the dropped messages from the database")
	}
}

// Past 100 missed messages the client reloads the history instead.
func TestResumingTooFarBackAsksForAResync(t *testing.T) {
	e := newSocketEnv(t)
	c, _ := e.run(t, e.owner, "tok7")
	e.chat.store(101)
	resume(t, c, 0)
	if m := c.next(t); m.Type != usecase.SocketChatResync {
		t.Fatalf("got %+v, want chat.resync", m)
	}
	// Not resumed: live messages wait for the next resume.
	e.chat.publish(e.chat.store(1)[0])
	settle(t, c)
	c.nothingWritten(t)
	resume(t, c, 100)
	wantChat(t, c, 101, 102)
}

// A seq the club never reached (the client's cache outlived the data) asks
// for a resync instead of silently skipping every message up to it.
func TestResumingPastTheLatestSeqAsksForAResync(t *testing.T) {
	e := newSocketEnv(t)
	c, _ := e.run(t, e.owner, "tok7")
	e.chat.store(3)
	resume(t, c, 50)
	if m := c.next(t); m.Type != usecase.SocketChatResync {
		t.Fatalf("got %+v, want chat.resync", m)
	}
	e.chat.publish(e.chat.store(1)[0])
	settle(t, c)
	c.nothingWritten(t)
	resume(t, c, 3)
	wantChat(t, c, 4)
	// At the latest seq: nothing to send, and live messages come through.
	e.chat.publish(e.chat.store(1)[0])
	wantChat(t, c, 5)
}

// chat.send is acked with the stored message (RT-W4); the same id again gets
// the same ack and nothing new goes out (RT-W3, E9). Everyone, the sender
// too, gets it once as chat.message.
func TestSendIsAckedOnceAndRetriesGetTheSameAckE9(t *testing.T) {
	e := newSocketEnv(t)
	me, _ := e.run(t, e.owner, "tok7")
	friend, _ := e.run(t, e.friend, "tok8")
	resume(t, me, 0)
	resume(t, friend, 0)
	settle(t, me)
	settle(t, friend)
	for i := 0; i < 2; i++ {
		me.send(t, usecase.SocketChatSend, "m-1", map[string]string{"body": "ไปวิ่งกัน"})
		ack := me.next(t)
		var msg usecase.ChatMessage
		if ack.Type != usecase.SocketChatAck || ack.ID != "m-1" || json.Unmarshal(ack.Payload, &msg) != nil ||
			msg.Seq != 1 || msg.Body != "ไปวิ่งกัน" {
			t.Fatalf("send %d: got %s %s %s, want the ack of seq 1", i, ack.Type, ack.ID, ack.Payload)
		}
		if i == 0 {
			wantChat(t, me, 1)
		}
	}
	wantChat(t, friend, 1)
	settle(t, me)
	settle(t, friend)
	me.nothingWritten(t)
	friend.nothingWritten(t)
}

// A refused send answers error with the message's id and the reason; a
// malformed one BAD_MESSAGE. The connection stays.
func TestRefusedSendsAnswerAnErrorWithTheirID(t *testing.T) {
	e := newSocketEnv(t)
	c, _ := e.run(t, e.owner, "tok7")
	for _, tc := range []struct {
		payload any
		code    string
	}{
		{map[string]string{"body": ""}, "CHAT_MESSAGE_LENGTH"},
		{map[string]int{"body": 1}, "BAD_MESSAGE"},
		{nil, "BAD_MESSAGE"},
	} {
		c.send(t, usecase.SocketChatSend, "m-x", tc.payload)
		m := c.next(t)
		if m.Type != usecase.SocketError || m.ID != "m-x" || payloadOf(t, m)["code"] != tc.code {
			t.Fatalf("%v: got %s %s %s, want error %s", tc.payload, m.Type, m.ID, m.Payload, tc.code)
		}
	}
	c.send(t, usecase.SocketChatResume, "r", map[string]int{"afterSeq": -1})
	if m := c.next(t); m.Type != usecase.SocketError || payloadOf(t, m)["code"] != "BAD_MESSAGE" {
		t.Fatalf("bad resume: got %+v", m)
	}
	settle(t, c)
}

// A member who already left but whose connection hasn't closed yet can't
// send: CLUB_NOT_FOUND, nothing stored (RT-W2, E5).
func TestALeaverCannotSendE5(t *testing.T) {
	e := newSocketEnv(t)
	c, _ := e.run(t, e.friend, "tok8")
	e.clubs.setMember(socketClub, 8, false)
	c.send(t, usecase.SocketChatSend, "m-1", map[string]string{"body": "ยังอยู่ไหม"})
	m := c.next(t)
	if m.Type != usecase.SocketError || m.ID != "m-1" || payloadOf(t, m)["code"] != "CLUB_NOT_FOUND" {
		t.Fatalf("got %s %s, want error CLUB_NOT_FOUND", m.Type, m.Payload)
	}
	if len(e.chat.msgs) != 0 {
		t.Fatal("a leaver's message was stored")
	}
}

// The database failing during a resume closes with 1011: the client
// reconnects and resumes from where it was.
func TestAFailedChatReadClosesToRetry(t *testing.T) {
	e := newSocketEnv(t)
	c, done := e.run(t, e.owner, "tok7")
	e.chat.setFailRead(true)
	resume(t, c, 0)
	wantClosed(t, c, done, usecase.SocketCloseInternal)
}
