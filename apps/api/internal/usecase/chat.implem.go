package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/models/composeModel"
	apperror "tiny-habit-club/api/shared/error"
	"tiny-habit-club/api/shared/events"
	"tiny-habit-club/api/shared/utils"
	"tiny-habit-club/api/third-party/storage"
)

var (
	ErrChatMessageLength    = apperror.BadRequest("CHAT_MESSAGE_LENGTH", "ข้อความต้องยาว 1–1,000 ตัวอักษร")
	ErrChatMessageIDInvalid = apperror.BadRequest("CHAT_MESSAGE_ID_INVALID", "ส่งข้อความไม่สำเร็จ กรุณาลองใหม่")
	ErrChatCursorInvalid    = apperror.BadRequest("CHAT_CURSOR_INVALID", "โหลดข้อความเก่ากว่าไม่ได้ กรุณาลองใหม่")
)

type chatUsecase struct {
	cfg      *config.Config
	tx       repository.Transactor
	clubs    repository.ClubRepository
	messages repository.ChatRepository
	users    repository.UserRepository
	hub      *events.ClubSocketHub
	storage  storage.Storage
	clock    utils.Clock
}

// NewChatUsecase returns the ChatUsecase.
func NewChatUsecase(cfg *config.Config, tx repository.Transactor, clubs repository.ClubRepository,
	messages repository.ChatRepository, users repository.UserRepository, hub *events.ClubSocketHub,
	st storage.Storage, clock utils.Clock) ChatUsecase {
	return &chatUsecase{cfg: cfg, tx: tx, clubs: clubs, messages: messages, users: users, hub: hub, storage: st,
		clock: clock}
}

func (u *chatUsecase) History(ctx context.Context, userID uint, clubPublicID, before string) (*ChatPage, error) {
	clubID, err := u.clubs.MemberClubID(ctx, clubPublicID, userID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrClubNotFound
	}
	if err != nil {
		return nil, apperror.Internal(err)
	}
	var cursor int64
	if before != "" {
		if cursor, err = strconv.ParseInt(before, 10, 64); err != nil || cursor <= 0 {
			return nil, ErrChatCursorInvalid
		}
	}
	// One more than a page tells whether an older page exists.
	rows, err := u.messages.Before(ctx, clubID, cursor, ChatPageSize+1)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	page := &ChatPage{}
	if len(rows) > ChatPageSize {
		rows = rows[1:] // oldest first: the extra one is the first
		page.NextBefore = rows[0].Seq
	}
	if page.Items, err = u.views(ctx, rows); err != nil {
		return nil, err
	}
	return page, nil
}

func (u *chatUsecase) Send(ctx context.Context, clubID, userID uint, clientMsgID, body string) (*ChatMessage, error) {
	if !validClientMsgID(clientMsgID) {
		return nil, ErrChatMessageIDInvalid
	}
	body = utils.TrimText(body)
	if n := utils.CharCount(body); n < 1 || n > ChatBodyMaxChars || len(body) > ChatBodyMaxBytes {
		return nil, ErrChatMessageLength
	}
	var row composeModel.ChatMessageRow
	created := false
	err := u.tx.InTx(ctx, func(ctx context.Context) error {
		if err := u.messages.LockClub(ctx, clubID); err != nil {
			return err
		}
		// Again under the lock: the member may have left while waiting for it
		// (RT-W2, as check-ins do, task 052). Nothing is written then.
		active, err := u.clubs.IsActiveMember(ctx, clubID, userID)
		if err != nil {
			return err
		}
		if !active {
			return ErrClubNotFound
		}
		sender, err := u.users.FindByID(ctx, userID)
		if err != nil {
			return err
		}
		m, err := u.messages.FindByClientID(ctx, clubID, userID, clientMsgID)
		if errors.Is(err, repository.ErrNotFound) {
			// Read the time under the lock, so created_at follows seq.
			m = &models.ChatMessage{ClubID: clubID, UserID: userID, ClientMsgID: clientMsgID, Body: body,
				CreatedAt: u.clock.Now()}
			if err = u.messages.Append(ctx, m); err == nil {
				created = true
			}
		}
		if err != nil {
			return err
		}
		row = composeModel.ChatMessageRow{Seq: m.Seq, ClientMsgID: m.ClientMsgID, Body: m.Body, CreatedAt: m.CreatedAt,
			Sender: composeModel.ActivityActor{UserID: sender.ID, PublicID: sender.PublicID,
				DisplayName: sender.DisplayName, AvatarKey: sender.AvatarKey, Active: true}}
		return nil
	})
	if err != nil {
		return nil, mapStreamErr(err)
	}
	// Committed: from here nothing may fail, or the message would be stored
	// but never sent out, and a retry (the duplicate path) wouldn't send it
	// either. The view outlives a cancelled request, and a picture that can't
	// be signed is left out.
	msg := u.view(context.WithoutCancel(ctx), row)
	if created {
		// Stored first, then sent out (RT-W5). A duplicate was sent out the first time.
		data, _ := json.Marshal(msg) // plain strings and numbers: can't fail
		u.hub.PublishChat(events.ChatMessage{ClubID: clubID, Seq: msg.Seq, Data: data})
	}
	return msg, nil
}

// view is one message without failing: no picture if it can't be signed.
func (u *chatUsecase) view(ctx context.Context, r composeModel.ChatMessageRow) *ChatMessage {
	m := chatView(r, u.cfg.Location)
	if key := r.Sender.AvatarKey; key != nil {
		if s, err := u.storage.PresignGet(ctx, *key, AvatarURLTTL); err == nil {
			m.Sender.AvatarURL = &s
		}
	}
	return &m
}

func chatView(r composeModel.ChatMessageRow, loc *time.Location) ChatMessage {
	return ChatMessage{Seq: r.Seq, ClientMsgID: r.ClientMsgID, Body: r.Body,
		SentAt: r.CreatedAt.In(loc).Format(time.RFC3339),
		Sender: ChatSender{ID: r.Sender.PublicID, DisplayName: r.Sender.DisplayName, HasLeft: !r.Sender.Active}}
}

func (u *chatUsecase) After(ctx context.Context, clubID uint, afterSeq int64, limit int) ([]ChatMessage, error) {
	rows, err := u.messages.After(ctx, clubID, afterSeq, limit)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return u.views(ctx, rows)
}

func (u *chatUsecase) LastSeq(ctx context.Context, clubID uint) (int64, error) {
	seq, err := u.messages.LastSeq(ctx, clubID)
	if err != nil {
		return 0, apperror.Internal(err)
	}
	return seq, nil
}

// views turns rows into messages: the sender's picture is one short-lived
// URL per sender.
func (u *chatUsecase) views(ctx context.Context, rows []composeModel.ChatMessageRow) ([]ChatMessage, error) {
	urls := map[string]*string{}
	out := make([]ChatMessage, 0, len(rows))
	for _, r := range rows {
		m := chatView(r, u.cfg.Location)
		if key := r.Sender.AvatarKey; key != nil {
			url, ok := urls[*key]
			if !ok {
				s, err := u.storage.PresignGet(ctx, *key, AvatarURLTTL)
				if err != nil {
					return nil, apperror.Internal(err)
				}
				url = &s
				urls[*key] = url
			}
			m.Sender.AvatarURL = url
		}
		out = append(out, m)
	}
	return out, nil
}

// validClientMsgID: 1–64 of A–Z a–z 0–9 - _ (a UUID fits).
func validClientMsgID(s string) bool {
	if s == "" || len(s) > chatClientIDMaxLen {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return false
		}
	}
	return true
}
