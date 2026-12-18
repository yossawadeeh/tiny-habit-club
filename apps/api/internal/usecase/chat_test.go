package usecase_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/models/composeModel"
	"tiny-habit-club/api/shared/events"
	"tiny-habit-club/api/shared/utils"
)

// memChat is the chat table in memory.
type memChat struct{ rows []models.ChatMessage }

func (m *memChat) LockClub(context.Context, uint) error { return nil }

func (m *memChat) FindByClientID(_ context.Context, clubID, userID uint, id string) (*models.ChatMessage, error) {
	for i := range m.rows {
		if r := m.rows[i]; r.ClubID == clubID && r.UserID == userID && r.ClientMsgID == id {
			return &r, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (m *memChat) Append(_ context.Context, msg *models.ChatMessage) error {
	msg.Seq = int64(len(m.rows) + 1)
	m.rows = append(m.rows, *msg)
	return nil
}

func (m *memChat) LastSeq(context.Context, uint) (int64, error) { return int64(len(m.rows)), nil }

func (m *memChat) After(context.Context, uint, int64, int) ([]composeModel.ChatMessageRow, error) {
	return nil, nil
}

func (m *memChat) Before(context.Context, uint, int64, int) ([]composeModel.ChatMessageRow, error) {
	return nil, nil
}

// brokenSigner can't sign picture URLs (S3 config or clock trouble).
type brokenSigner struct{ *fakeStorage }

func (brokenSigner) PresignGet(context.Context, string, time.Duration) (string, error) {
	return "", errors.New("presign failed")
}

// Once the message is committed, Send can't fail: a picture that can't be
// signed is left out, and the message is still sent out (RT-W5). Otherwise it
// would be stored but never published, and the retry (a duplicate) wouldn't
// publish it either.
func TestSendPublishesAStoredMessageEvenWhenItsPictureCantBeSigned(t *testing.T) {
	users := newFakeUsers()
	key := "avatars/u.jpg"
	sender := &models.User{PublicID: "u-pub", Email: "m@x.com", DisplayName: "มายด์", AvatarKey: &key}
	if err := users.Create(context.Background(), sender); err != nil {
		t.Fatal(err)
	}
	clubs := newFakeClubs()
	clubs.addMember(1, sender.ID)
	hub := events.NewClubSocketHub(events.NewSessionRevocations(), events.NewClubAccess(), utils.NewSystemClock())
	sub := hub.Subscribe(1, 99, "u99", "s99")
	defer sub.Close()
	chat := &memChat{}
	uc := usecase.NewChatUsecase(testConfig(t), fakeTx{}, clubs, chat, users, hub,
		brokenSigner{newFakeStorage()}, &utils.FixedClock{T: time.Date(2026, 11, 25, 0, 3, 0, 0, time.UTC)})

	// The request is gone by the time it commits: still sent out.
	ctx, cancel := context.WithCancel(context.Background())
	msg, err := uc.Send(ctx, 1, sender.ID, "c-1", "ไปวิ่งกัน")
	cancel()
	if err != nil || msg.Seq != 1 || msg.Sender.AvatarURL != nil || msg.SentAt != "2026-11-25T07:03:00+07:00" {
		t.Fatalf("Send = %+v, %v", msg, err)
	}
	select {
	case ev := <-sub.Chat():
		var got usecase.ChatMessage
		if err := json.Unmarshal(ev.Data, &got); err != nil || ev.Seq != 1 || got.Body != "ไปวิ่งกัน" {
			t.Fatalf("published %s (%v)", ev.Data, err)
		}
	default:
		t.Fatal("the stored message was not published")
	}
	// The retry gets the same message and publishes nothing more.
	if again, err := uc.Send(context.Background(), 1, sender.ID, "c-1", "ไปวิ่งกัน"); err != nil || again.Seq != 1 {
		t.Fatalf("retry = %+v, %v", again, err)
	}
	if len(sub.Chat()) != 0 || len(chat.rows) != 1 {
		t.Fatal("the retry stored or published again")
	}
}

// A message is also capped at 16 KB of UTF-8, so 1,000 heavy graphemes can't
// outgrow the socket's 64 KB frame limit; the cap itself is fine.
func TestSendCapsAMessageAt16KB(t *testing.T) {
	users := newFakeUsers()
	sender := &models.User{PublicID: "u-pub", Email: "m@x.com", DisplayName: "มายด์"}
	if err := users.Create(context.Background(), sender); err != nil {
		t.Fatal(err)
	}
	clubs := newFakeClubs()
	clubs.addMember(1, sender.ID)
	hub := events.NewClubSocketHub(events.NewSessionRevocations(), events.NewClubAccess(), utils.NewSystemClock())
	chat := &memChat{}
	uc := usecase.NewChatUsecase(testConfig(t), fakeTx{}, clubs, chat, users, hub,
		newFakeStorage(), &utils.FixedClock{T: time.Date(2026, 11, 25, 0, 3, 0, 0, time.UTC)})

	family := "👨‍👩‍👧‍👦" // one character, 25 bytes
	heavy := strings.Repeat(family, 1000)
	if _, err := uc.Send(context.Background(), 1, sender.ID, "c-1", heavy); !errors.Is(err, usecase.ErrChatMessageLength) {
		t.Fatalf("1,000 characters of 25,000 bytes: err = %v, want CHAT_MESSAGE_LENGTH", err)
	}
	atCap := strings.Repeat(family, 655) + "123456789" // 664 characters, 16,384 bytes
	if len(atCap) != usecase.ChatBodyMaxBytes {
		t.Fatalf("setup: %d bytes", len(atCap))
	}
	if _, err := uc.Send(context.Background(), 1, sender.ID, "c-2", atCap); err != nil {
		t.Fatalf("16,384 bytes: %v", err)
	}
	if _, err := uc.Send(context.Background(), 1, sender.ID, "c-3", atCap+"1"); !errors.Is(err, usecase.ErrChatMessageLength) {
		t.Fatalf("16,385 bytes: err = %v, want CHAT_MESSAGE_LENGTH", err)
	}
	if len(chat.rows) != 1 {
		t.Fatalf("stored %d messages, want 1", len(chat.rows))
	}
}
