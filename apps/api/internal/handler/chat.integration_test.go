//go:build integration

package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"gorm.io/gorm"

	"tiny-habit-club/api/internal/usecase"
)

// chatSocket is a member's open socket with chat delivery started (chat.resume).
func chatSocket(t *testing.T, c *http.Client, base string, after int64) *wsConn {
	t.Helper()
	w := openSocket(t, c, base)
	w.send(t, usecase.SocketMessage{Type: usecase.SocketChatResume, Payload: json.RawMessage(`{"afterSeq":` +
		strconv.FormatInt(after, 10) + `}`)})
	return w
}

func chatSend(t *testing.T, w *wsConn, id, body string) {
	t.Helper()
	payload, _ := json.Marshal(map[string]string{"body": body})
	w.send(t, usecase.SocketMessage{Type: usecase.SocketChatSend, ID: id, Payload: payload})
}

// held keeps the chat.message that ackOf read past, for chatMessages.
var held = struct {
	sync.Mutex
	m map[*wsConn][]usecase.SocketMessage
}{m: map[*wsConn][]usecase.SocketMessage{}}

// nextChat is the next message, held ones first.
func nextChat(t *testing.T, w *wsConn) usecase.SocketMessage {
	t.Helper()
	held.Lock()
	if q := held.m[w]; len(q) > 0 {
		held.m[w] = q[1:]
		held.Unlock()
		return q[0]
	}
	held.Unlock()
	return w.next(t)
}

// ackOf waits for the ack of id; chat.message on the way (the sender gets
// its own message too) is held for chatMessages.
func ackOf(t *testing.T, w *wsConn, id string) usecase.ChatMessage {
	t.Helper()
	m := w.next(t)
	for m.Type == usecase.SocketChatMessage {
		held.Lock()
		held.m[w] = append(held.m[w], m)
		held.Unlock()
		m = w.next(t)
	}
	var msg usecase.ChatMessage
	if m.Type != usecase.SocketChatAck || m.ID != id || json.Unmarshal(m.Payload, &msg) != nil {
		t.Fatalf("got %s %s %s, want chat.ack %s", m.Type, m.ID, m.Payload, id)
	}
	return msg
}

// chatMessages reads n messages, which must all be chat.message.
func chatMessages(t *testing.T, w *wsConn, n int) []usecase.ChatMessage {
	t.Helper()
	out := make([]usecase.ChatMessage, 0, n)
	for len(out) < n {
		m := nextChat(t, w)
		var msg usecase.ChatMessage
		if m.Type != usecase.SocketChatMessage || json.Unmarshal(m.Payload, &msg) != nil ||
			m.ID != strconv.FormatInt(msg.Seq, 10) {
			t.Fatalf("got %s %s %s, want chat.message", m.Type, m.ID, m.Payload)
		}
		out = append(out, msg)
	}
	return out
}

// quiet: nothing more arrives before the answer to a ping.
func (w *wsConn) quiet(t *testing.T) {
	t.Helper()
	w.alive(t)
}

func chatRows(t *testing.T, s *streamServer, base string) int64 {
	t.Helper()
	var n int64
	if err := s.db.Raw("SELECT count(*) FROM chat_messages WHERE club_id = ?", clubDBID(t, s, base)).Scan(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

func userID(t *testing.T, s *streamServer, email string) uint {
	t.Helper()
	u, err := s.users.FindByEmail(context.Background(), email)
	if err != nil {
		t.Fatal(err)
	}
	return u.ID
}

// joinStreamClub makes c a member of the club at base.
func joinStreamClub(t *testing.T, s *streamServer, c *http.Client, base string) {
	t.Helper()
	var token string
	if err := s.db.Raw("SELECT invite_token FROM clubs WHERE id = ?", clubDBID(t, s, base)).Scan(&token).Error; err != nil {
		t.Fatal(err)
	}
	if st, code := send(t, c, http.MethodPost, s.srv.URL+"/api/invites/"+token+"/join", "", nil, nil); st != 200 {
		t.Fatalf("join: %d %s", st, code)
	}
}

func wantSeqs(t *testing.T, got []usecase.ChatMessage, from int64) {
	t.Helper()
	for i, m := range got {
		if m.Seq != from+int64(i) {
			t.Fatalf("message %d has seq %d, want %d (all: %v)", i, m.Seq, from+int64(i), seqsOf(got))
		}
	}
}

func seqsOf(msgs []usecase.ChatMessage) []int64 {
	out := make([]int64, 0, len(msgs))
	for _, m := range msgs {
		out = append(out, m.Seq)
	}
	return out
}

// The network drops before the ack and the client sends the same message
// again, on a new connection: one row, the same ack both times, and the
// others get it once (E9, RT-W3, US-10.1 AC6).
func TestTheSameClientMsgIDTwiceStoresOneMessageE9(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	owner, _ := signUpAs(t, s.srv, "มายด์")
	friend, _ := signUpAs(t, s.srv, "บอส")
	base, _ := newStreamClub(t, s, owner, friend)
	watcher := chatSocket(t, friend, base, 0)

	first := chatSocket(t, owner, base, 0)
	chatSend(t, first, "dup-1", "รอแป๊บนะ")
	ack1 := ackOf(t, first, "dup-1")
	_ = first.conn.CloseNow()

	again := chatSocket(t, owner, base, 0) // resumes and gets its own message back
	if got := chatMessages(t, again, 1); got[0].ClientMsgID != "dup-1" {
		t.Fatalf("resume brought %+v", got)
	}
	chatSend(t, again, "dup-1", "รอแป๊บนะ")
	ack2 := ackOf(t, again, "dup-1")
	if ack1 != ack2 || ack1.Seq != 1 || ack1.Body != "รอแป๊บนะ" || ack1.Sender.DisplayName != "มายด์" {
		t.Fatalf("acks differ or wrong: %+v vs %+v", ack1, ack2)
	}
	if n := chatRows(t, s, base); n != 1 {
		t.Fatalf("%d rows, want 1", n)
	}
	if got := chatMessages(t, watcher, 1); got[0].Seq != 1 {
		t.Fatalf("watcher got %+v", got)
	}
	watcher.quiet(t)
	again.quiet(t)
}

// B's connection drops while A sends 20 messages; B reconnects and resumes
// from its last seq: all 20, in order, none twice, then live ones again
// (E8, RT-W6, US-10.1 AC7).
func TestReconnectingGetsTheTwentyMissedInOrderE8(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	owner, _ := signUpAs(t, s.srv, "มายด์")
	friend, _ := signUpAs(t, s.srv, "บอส")
	base, _ := newStreamClub(t, s, owner, friend)
	a := chatSocket(t, owner, base, 0)
	b := chatSocket(t, friend, base, 0)
	for i := 1; i <= 2; i++ {
		chatSend(t, a, fmt.Sprintf("before-%d", i), fmt.Sprintf("ก่อน %d", i))
		ackOf(t, a, fmt.Sprintf("before-%d", i))
	}
	seen := chatMessages(t, b, 2)
	last := seen[len(seen)-1].Seq
	_ = b.conn.CloseNow()

	for i := 1; i <= 20; i++ {
		chatSend(t, a, fmt.Sprintf("m-%d", i), fmt.Sprintf("ข้อความ %d", i))
		ackOf(t, a, fmt.Sprintf("m-%d", i))
	}
	back := chatSocket(t, friend, base, last)
	missed := chatMessages(t, back, 20)
	wantSeqs(t, missed, last+1)
	for i, m := range missed {
		if m.Body != fmt.Sprintf("ข้อความ %d", i+1) {
			t.Fatalf("message %d is %q", i, m.Body)
		}
	}
	back.quiet(t)
	chatSend(t, a, "live", "กลับมาแล้ว")
	if got := chatMessages(t, back, 1); got[0].Seq != last+21 || got[0].Body != "กลับมาแล้ว" {
		t.Fatalf("live after resume: %+v", got)
	}
	back.quiet(t)
}

// Past 100 missed messages the client is told to reload instead (RT-W6), and
// a seq the club never reached gets the same answer; resuming from a seq at
// most 100 back then catches up and goes live.
func TestResumingPastAHundredMissedAsksForAResync(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	owner, _ := signUpAs(t, s.srv, "มายด์")
	friend, _ := signUpAs(t, s.srv, "บอส")
	base, _ := newStreamClub(t, s, owner, friend)
	a := openSocket(t, owner, base) // sends only: no chat.resume
	for i := 1; i <= 101; i++ {
		chatSend(t, a, fmt.Sprintf("m-%d", i), fmt.Sprintf("ข้อความ %d", i))
		ackOf(t, a, fmt.Sprintf("m-%d", i))
	}
	for _, after := range []int64{0, 500} {
		b := chatSocket(t, friend, base, after)
		if m := nextChat(t, b); m.Type != usecase.SocketChatResync {
			t.Fatalf("resume after %d: got %s %s, want chat.resync", after, m.Type, m.Payload)
		}
		chatSend(t, a, fmt.Sprintf("x-%d", after), "ระหว่างรอ")
		ackOf(t, a, fmt.Sprintf("x-%d", after))
		b.quiet(t) // not resumed: live messages wait
		_ = b.conn.CloseNow()
	}
	// 103 messages now: from seq 3 the 100 missed come in order, then live.
	b := chatSocket(t, friend, base, 3)
	missed := chatMessages(t, b, 100)
	wantSeqs(t, missed, 4)
	b.quiet(t)
	chatSend(t, a, "live", "กลับมาแล้ว")
	ackOf(t, a, "live")
	if got := chatMessages(t, b, 1); got[0].Seq != 104 {
		t.Fatalf("live after resume: %+v", got)
	}
}

// Two members send 25 messages each at the same time. seq follows the order
// the server stored them: 1..50 without gaps, created_at in the same order,
// each sender's messages in the order they were sent, and a third member sees
// exactly that order (US-10.1 AC5).
func TestSimultaneousSendersGetSeqInCommitOrderAC5(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	owner, _ := signUpAs(t, s.srv, "มายด์")
	friend, _ := signUpAs(t, s.srv, "บอส")
	third, _ := signUpAs(t, s.srv, "ต้น")
	base, _ := newStreamClub(t, s, owner, friend)
	joinStreamClub(t, s, third, base)
	watcher := chatSocket(t, third, base, 0)
	a, b := chatSocket(t, owner, base, 0), chatSocket(t, friend, base, 0)

	const each = 25
	var wg sync.WaitGroup
	for _, w := range []struct {
		conn *wsConn
		tag  string
	}{{a, "A"}, {b, "B"}} {
		wg.Add(1)
		go func(conn *wsConn, tag string) {
			defer wg.Done()
			for i := 1; i <= each; i++ {
				payload, _ := json.Marshal(map[string]string{"body": fmt.Sprintf("%s %d", tag, i)})
				data, _ := json.Marshal(usecase.SocketMessage{Type: usecase.SocketChatSend,
					ID: fmt.Sprintf("%s-%d", tag, i), Payload: payload})
				if err := conn.conn.Write(context.Background(), websocket.MessageText, data); err != nil {
					t.Error(err)
					return
				}
			}
		}(w.conn, w.tag)
	}
	wg.Wait()

	got := chatMessages(t, watcher, 2*each)
	wantSeqs(t, got, 1)
	next := map[string]int{"A": 1, "B": 1}
	for _, m := range got {
		tag, n, _ := strings.Cut(m.Body, " ")
		if n != strconv.Itoa(next[tag]) {
			t.Fatalf("%s's messages out of order: got %q, want %s %d", tag, m.Body, tag, next[tag])
		}
		next[tag]++
	}
	var rows []struct {
		Seq       int64
		CreatedAt time.Time
	}
	s.db.Raw("SELECT seq, created_at FROM chat_messages WHERE club_id = ? ORDER BY seq", clubDBID(t, s, base)).Scan(&rows)
	if len(rows) != 2*each {
		t.Fatalf("%d rows", len(rows))
	}
	for i := 1; i < len(rows); i++ {
		if rows[i].Seq != rows[i-1].Seq+1 || rows[i].CreatedAt.Before(rows[i-1].CreatedAt) {
			t.Fatalf("rows out of order at %d: %+v %+v", i, rows[i-1], rows[i])
		}
	}
	// Each sender's socket got its acks and the same 50 messages in the same order.
	for _, w := range []*wsConn{a, b} {
		var live []usecase.ChatMessage
		acks := 0
		for len(live) < 2*each || acks < each {
			m := w.next(t)
			switch m.Type {
			case usecase.SocketChatAck:
				acks++
			case usecase.SocketChatMessage:
				var msg usecase.ChatMessage
				_ = json.Unmarshal(m.Payload, &msg)
				live = append(live, msg)
			default:
				t.Fatalf("unexpected %s %s", m.Type, m.Payload)
			}
		}
		wantSeqs(t, live, 1)
		w.quiet(t)
	}
	watcher.quiet(t)
}

// Only an active member can send: an outsider and a member who left get
// CLUB_NOT_FOUND and nothing is stored (RT-W2, E5).
func TestOutsidersAndLeaversCannotSendRTW2(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	owner, _ := signUpAs(t, s.srv, "มายด์")
	friend, friendEmail := signUpAs(t, s.srv, "บอส")
	_, outsiderEmail := signUpAs(t, s.srv, "คนนอก")
	base, _ := newStreamClub(t, s, owner, friend)
	clubID := clubDBID(t, s, base)
	ctx := context.Background()

	_, err := s.chat.Send(ctx, clubID, userID(t, s, outsiderEmail), "x-1", "แอบส่ง")
	if !errors.Is(err, usecase.ErrClubNotFound) {
		t.Fatalf("outsider: %v", err)
	}
	tab := chatSocket(t, friend, base, 0)
	if st, code := send(t, friend, http.MethodPost, base+"/leave", "", nil, nil); st != 200 {
		t.Fatalf("leave: %d %s", st, code)
	}
	if m := tab.next(t); m.Type != "access.revoked" {
		t.Fatalf("got %+v, want access.revoked", m)
	}
	tab.closedWith(t, 4404, 2*time.Second)
	_, err = s.chat.Send(ctx, clubID, userID(t, s, friendEmail), "x-2", "ยังอยู่ไหม")
	if !errors.Is(err, usecase.ErrClubNotFound) {
		t.Fatalf("leaver: %v", err)
	}
	if n := chatRows(t, s, base); n != 0 {
		t.Fatalf("%d rows stored", n)
	}
}

// The member leaves while their message waits for the club's lock: the
// check under the lock sees it, so it gets CLUB_NOT_FOUND and nothing is
// written (RT-W2, as tasks 052 and 023).
func TestLeavingWhileAMessageWaitsForTheLockStoresNothing(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	owner, _ := signUpAs(t, s.srv, "มายด์")
	friend, friendEmail := signUpAs(t, s.srv, "บอส")
	base, _ := newStreamClub(t, s, owner, friend)
	clubID, friendID := clubDBID(t, s, base), userID(t, s, friendEmail)

	locked, release := make(chan struct{}), make(chan struct{})
	txDone := make(chan error, 1)
	go func() {
		txDone <- s.db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Exec("SELECT id FROM clubs WHERE id = ? FOR NO KEY UPDATE", clubID).Error; err != nil {
				return err
			}
			close(locked)
			<-release
			return tx.Exec("UPDATE club_members SET left_at = now() WHERE club_id = ? AND user_id = ? AND left_at IS NULL",
				clubID, friendID).Error
		})
	}()
	<-locked
	sent := make(chan error, 1)
	go func() {
		_, err := s.chat.Send(context.Background(), clubID, friendID, "late-1", "ส่งทัน")
		sent <- err
	}()
	select {
	case err := <-sent:
		t.Fatalf("send didn't wait for the club's lock: %v", err)
	case <-time.After(300 * time.Millisecond):
	}
	close(release)
	if err := <-txDone; err != nil {
		t.Fatal(err)
	}
	if err := <-sent; !errors.Is(err, usecase.ErrClubNotFound) {
		t.Fatalf("send = %v, want CLUB_NOT_FOUND", err)
	}
	if n := chatRows(t, s, base); n != 0 {
		t.Fatalf("%d rows stored", n)
	}
}

// 1–1,000 characters after trimming, counted like the check-in message (a
// Thai letter with its marks is one): 0, blank and 1,001 are refused, 1,000
// is stored as sent (US-10.1 AC2).
func TestMessagesAreOneToOneThousandCharactersAC2(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	owner, _ := signUpAs(t, s.srv, "มายด์")
	base, _ := newStreamClub(t, s, owner, nil)
	w := chatSocket(t, owner, base, 0)
	for i, body := range []string{"", "   \n ", strings.Repeat("ก่", 1001), strings.Repeat("👍🏽", 1001)} {
		id := fmt.Sprintf("bad-%d", i)
		chatSend(t, w, id, body)
		m := w.next(t)
		var p struct{ Code string }
		_ = json.Unmarshal(m.Payload, &p)
		if m.Type != usecase.SocketError || m.ID != id || p.Code != "CHAT_MESSAGE_LENGTH" {
			t.Fatalf("%d chars: got %s %s %s", len([]rune(body)), m.Type, m.ID, m.Payload)
		}
	}
	for i, body := range []string{strings.Repeat("ก่", 1000), strings.Repeat("👍🏽", 1000), "ดู https://example.com"} {
		id := fmt.Sprintf("ok-%d", i)
		chatSend(t, w, id, "  "+body+"  ")
		if got := ackOf(t, w, id); got.Body != body {
			t.Fatalf("stored %q…, want it trimmed", got.Body[:20])
		}
		chatMessages(t, w, 1)
	}
	if n := chatRows(t, s, base); n != 3 {
		t.Fatalf("%d rows, want 3", n)
	}
	w.quiet(t)
}

type chatPage struct {
	Items      []usecase.ChatMessage `json:"items"`
	NextBefore *string               `json:"nextBefore"`
}

func history(t *testing.T, c *http.Client, base, before string) (chatPage, int, string) {
	t.Helper()
	url := base + "/messages"
	if before != "" {
		url += "?before=" + before
	}
	var p chatPage
	st, code := send(t, c, http.MethodGet, url, "", nil, &p)
	return p, st, code
}

// The history: the latest 50 first, then older pages down to the first
// message (AC8); a member who joined later sees everything (E13); senders
// show their current name (E11), and one who left is still there, marked
// (AC11). Outsiders get 404, a bad cursor 400.
func TestHistoryPagesBackToTheFirstMessageAC8E11E13AC11(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	owner, ownerEmail := signUpAs(t, s.srv, "มายด์")
	friend, friendEmail := signUpAs(t, s.srv, "บอส")
	late, _ := signUpAs(t, s.srv, "มาทีหลัง")
	outsider, _ := signUpAs(t, s.srv, "คนนอก")
	base, _ := newStreamClub(t, s, owner, friend)
	clubID := clubDBID(t, s, base)
	ctx := context.Background()
	if _, err := s.chat.Send(ctx, clubID, userID(t, s, friendEmail), "f-1", "สวัสดีทุกคน"); err != nil {
		t.Fatal(err)
	}
	ownerID := userID(t, s, ownerEmail)
	for i := 2; i <= 120; i++ {
		if _, err := s.chat.Send(ctx, clubID, ownerID, fmt.Sprintf("o-%d", i), fmt.Sprintf("ข้อความ %d", i)); err != nil {
			t.Fatal(err)
		}
	}
	if st, code := send(t, friend, http.MethodPost, base+"/leave", "", nil, nil); st != 200 {
		t.Fatalf("leave: %d %s", st, code)
	}
	s.db.Exec("UPDATE users SET display_name = ? WHERE id = ?", "มายด์ใหม่", ownerID)
	joinStreamClub(t, s, late, base)

	p1, st, code := history(t, late, base, "")
	if st != 200 || len(p1.Items) != 50 || p1.NextBefore == nil || *p1.NextBefore != "71" {
		t.Fatalf("page 1: %d %s, %d items, next %v", st, code, len(p1.Items), p1.NextBefore)
	}
	wantSeqs(t, p1.Items, 71)
	if p1.Items[0].Sender.DisplayName != "มายด์ใหม่" || p1.Items[0].Sender.HasLeft {
		t.Fatalf("sender now: %+v", p1.Items[0].Sender)
	}
	p2, _, _ := history(t, late, base, *p1.NextBefore)
	if len(p2.Items) != 50 || p2.NextBefore == nil || *p2.NextBefore != "21" {
		t.Fatalf("page 2: %d items, next %v", len(p2.Items), p2.NextBefore)
	}
	wantSeqs(t, p2.Items, 21)
	p3, _, _ := history(t, late, base, *p2.NextBefore)
	if len(p3.Items) != 20 || p3.NextBefore != nil {
		t.Fatalf("page 3: %d items, next %v", len(p3.Items), p3.NextBefore)
	}
	wantSeqs(t, p3.Items, 1)
	first := p3.Items[0]
	if first.Body != "สวัสดีทุกคน" || first.Sender.DisplayName != "บอส" || !first.Sender.HasLeft ||
		first.ClientMsgID != "f-1" || !strings.HasSuffix(first.SentAt, "+07:00") {
		t.Fatalf("the leaver's message: %+v", first)
	}

	if _, st, code := history(t, outsider, base, ""); st != 404 || code != "CLUB_NOT_FOUND" {
		t.Fatalf("outsider: %d %s", st, code)
	}
	if _, st, code := history(t, friend, base, ""); st != 404 || code != "CLUB_NOT_FOUND" {
		t.Fatalf("leaver: %d %s", st, code)
	}
	for _, bad := range []string{"abc", "0", "-3"} {
		if _, st, code := history(t, late, base, bad); st != 400 || code != "CHAT_CURSOR_INVALID" {
			t.Fatalf("before=%s: %d %s", bad, st, code)
		}
	}
}

// What came live is what the history shows after a refresh (PRD 7 Source of Truth).
func TestLiveMessagesMatchTheHistory(t *testing.T) {
	s := newStreamServer(t, 25*time.Second)
	owner, _ := signUpAs(t, s.srv, "มายด์")
	friend, _ := signUpAs(t, s.srv, "บอส")
	base, _ := newStreamClub(t, s, owner, friend)
	a, b := chatSocket(t, owner, base, 0), chatSocket(t, friend, base, 0)
	chatSend(t, a, "a-1", "ไปวิ่งกัน")
	ackOf(t, a, "a-1")
	chatSend(t, b, "b-1", "ไปสิ 🏃")
	ackOf(t, b, "b-1")
	live := chatMessages(t, a, 2)
	p, _, _ := history(t, owner, base, "")
	if len(p.Items) != 2 || p.Items[0] != live[0] || p.Items[1] != live[1] {
		t.Fatalf("history %+v\nlive %+v", p.Items, live)
	}
}
