package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"

	"go.uber.org/zap"

	apperror "tiny-habit-club/api/shared/error"
	"tiny-habit-club/api/shared/events"
)

// errChatRead: the chat's messages could not be read; the connection closes
// with 1011 and the client resumes from its last seq after reconnecting.
var errChatRead = errors.New("chat read failed")

// chatSend stores the client's message and acks it (RT-W4); the membership
// is checked again by Send under the club's lock (RT-W2). Everyone, the
// sender included, gets it as chat.message through the hub.
func (s *clubSocket) chatSend(ctx context.Context, conn SocketConn, m SocketMessage) error {
	var p struct {
		Body *string `json:"body"`
	}
	if len(m.Payload) == 0 || json.Unmarshal(m.Payload, &p) != nil || p.Body == nil {
		return s.send(ctx, conn, socketError(m.ID, "BAD_MESSAGE"))
	}
	sctx, cancel := context.WithTimeout(ctx, socketSendTimeout)
	msg, err := s.u.chat.Send(sctx, s.clubID, s.userID, m.ID, *p.Body)
	cancel()
	if err != nil {
		code := "INTERNAL"
		if ae, ok := apperror.As(err); ok {
			code = ae.Code
		}
		if code == "INTERNAL" {
			s.u.logger.Error("chat send failed", zap.Error(err))
		}
		return s.send(ctx, conn, socketError(m.ID, code))
	}
	s.sub.ClearTyping() // they are done typing: the next typing goes out at once
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	return s.send(ctx, conn, SocketMessage{Type: SocketChatAck, ID: m.ID, Payload: data})
}

// chatResume sends the messages after the client's last seq, then lets live
// ones through (RT-W6, E8). Too many missed, or a seq the club never reached
// (the client's cache outlived the data): chat.resync, and nothing more until
// the client resumes again.
func (s *clubSocket) chatResume(ctx context.Context, conn SocketConn, m SocketMessage) error {
	var p struct {
		AfterSeq *int64 `json:"afterSeq"`
	}
	if len(m.Payload) == 0 || json.Unmarshal(m.Payload, &p) != nil || p.AfterSeq == nil || *p.AfterSeq < 0 {
		return s.send(ctx, conn, socketError(m.ID, "BAD_MESSAGE"))
	}
	rctx, cancel := context.WithTimeout(ctx, s.u.checkTimeout)
	defer cancel()
	msgs, err := s.u.chat.After(rctx, s.clubID, *p.AfterSeq, chatResumeMax+1)
	ahead := false
	if err == nil && len(msgs) == 0 && *p.AfterSeq > 0 {
		var last int64
		last, err = s.u.chat.LastSeq(rctx, s.clubID)
		ahead = *p.AfterSeq > last
	}
	if err != nil {
		s.u.logger.Error("chat resume failed", zap.Error(err))
		return errChatRead
	}
	if ahead || len(msgs) > chatResumeMax {
		s.resumed = false
		return s.send(ctx, conn, SocketMessage{Type: SocketChatResync, Payload: json.RawMessage(emptyJSON)})
	}
	s.resumed, s.lastSent = true, *p.AfterSeq
	return s.sendChat(ctx, conn, msgs)
}

// deliver sends a published message in seq order: one already sent is
// skipped; one after a gap (publishes of separate commits may arrive out of
// order, or the buffer overflowed) first reads the gap from the database,
// which has it: seq is taken under the club's lock, so a message's
// predecessors committed before it did.
func (s *clubSocket) deliver(ctx context.Context, conn SocketConn, m events.ChatMessage) error {
	if !s.resumed || m.Seq <= s.lastSent {
		return nil
	}
	if m.Seq == s.lastSent+1 {
		if err := s.send(ctx, conn, chatMessage(m.Seq, m.Data)); err != nil {
			return err
		}
		s.lastSent = m.Seq
		return nil
	}
	return s.catchUp(ctx, conn)
}

// catchUp sends every stored message after lastSent.
func (s *clubSocket) catchUp(ctx context.Context, conn SocketConn) error {
	for s.resumed {
		rctx, cancel := context.WithTimeout(ctx, s.u.checkTimeout)
		msgs, err := s.u.chat.After(rctx, s.clubID, s.lastSent, chatResumeMax)
		cancel()
		if err != nil {
			s.u.logger.Error("chat catch-up failed", zap.Error(err))
			return errChatRead
		}
		if err := s.sendChat(ctx, conn, msgs); err != nil {
			return err
		}
		if len(msgs) < chatResumeMax {
			return nil
		}
	}
	return nil
}

func (s *clubSocket) sendChat(ctx context.Context, conn SocketConn, msgs []ChatMessage) error {
	for i := range msgs {
		data, err := json.Marshal(&msgs[i])
		if err != nil {
			return err
		}
		if err := s.send(ctx, conn, chatMessage(msgs[i].Seq, data)); err != nil {
			return err
		}
		s.lastSent = msgs[i].Seq
	}
	return nil
}

func chatMessage(seq int64, data []byte) SocketMessage {
	return SocketMessage{Type: SocketChatMessage, ID: strconv.FormatInt(seq, 10), Payload: data}
}
