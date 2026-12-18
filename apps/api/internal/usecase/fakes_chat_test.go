package usecase_test

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"sync"

	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/shared/events"
)

// fakeChat is the chat of club 1 in memory: Send stores and publishes like
// the real one (members only, same id → same message), store adds a message
// without publishing it, publish publishes one stored earlier.
type fakeChat struct {
	usecase.ChatUsecase
	hub   *events.ClubSocketHub
	clubs *socketClubs

	mu       sync.Mutex
	msgs     []usecase.ChatMessage
	byClient map[string]int64
	failRead bool
	reads    int
}

var errFakeChatRead = errors.New("db down")

func (f *fakeChat) Send(_ context.Context, clubID, userID uint, clientMsgID, body string) (*usecase.ChatMessage, error) {
	if body == "" {
		return nil, usecase.ErrChatMessageLength
	}
	if ok, _ := f.clubs.IsActiveMember(context.Background(), clubID, userID); !ok {
		return nil, usecase.ErrClubNotFound
	}
	f.mu.Lock()
	key := strconv.FormatUint(uint64(userID), 10) + "/" + clientMsgID
	if seq, ok := f.byClient[key]; ok {
		m := f.msgs[seq-1]
		f.mu.Unlock()
		return &m, nil
	}
	m := f.add(userID, clientMsgID, body)
	f.mu.Unlock()
	f.publish(m)
	return &m, nil
}

func (f *fakeChat) After(_ context.Context, _ uint, afterSeq int64, limit int) ([]usecase.ChatMessage, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reads++
	if f.failRead {
		return nil, errFakeChatRead
	}
	var out []usecase.ChatMessage
	for _, m := range f.msgs {
		if m.Seq > afterSeq && len(out) < limit {
			out = append(out, m)
		}
	}
	return out, nil
}

func (f *fakeChat) LastSeq(context.Context, uint) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failRead {
		return 0, errFakeChatRead
	}
	return int64(len(f.msgs)), nil
}

// add stores a message with the next seq; f.mu held.
func (f *fakeChat) add(userID uint, clientMsgID, body string) usecase.ChatMessage {
	if f.byClient == nil {
		f.byClient = map[string]int64{}
	}
	m := usecase.ChatMessage{Seq: int64(len(f.msgs) + 1), ClientMsgID: clientMsgID, Body: body,
		SentAt: "2026-11-25T07:03:00+07:00",
		Sender: usecase.ChatSender{ID: "u" + strconv.FormatUint(uint64(userID), 10)}}
	f.msgs = append(f.msgs, m)
	f.byClient[strconv.FormatUint(uint64(userID), 10)+"/"+clientMsgID] = m.Seq
	return m
}

// store adds n messages of user 8 without publishing them (their commits'
// publishes are still on their way).
func (f *fakeChat) store(n int) []usecase.ChatMessage {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]usecase.ChatMessage, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, f.add(8, "stored-"+strconv.Itoa(len(f.msgs)+1), "สวัสดี "+strconv.Itoa(len(f.msgs)+1)))
	}
	return out
}

func (f *fakeChat) publish(m usecase.ChatMessage) {
	data, _ := json.Marshal(m)
	f.hub.PublishChat(events.ChatMessage{ClubID: socketClub, Seq: m.Seq, Data: data})
}

func (f *fakeChat) readCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.reads
}

func (f *fakeChat) setFailRead(v bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.failRead = v
}
