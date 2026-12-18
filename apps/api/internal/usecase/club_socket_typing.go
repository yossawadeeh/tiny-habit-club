package usecase

import (
	"context"
	"encoding/json"

	"go.uber.org/zap"

	"tiny-habit-club/api/shared/events"
)

type typingPayload struct {
	MemberID string `json:"memberId"`
}

// typing passes the client's typing on to the club's other members (task 041,
// RT-W12). It is never stored, and nothing is answered: a typing sent too
// soon after the member's last one (from any tab) is dropped before it costs
// a database read, and only one that is passed on counts toward the limit, and one from someone who is no longer a member is ignored
// (checked again every time, E5): the connection closes when the revocation
// or the next heartbeat reaches it.
func (s *clubSocket) typing(ctx context.Context) error {
	if !s.sub.TypingDue() {
		return nil
	}
	cctx, cancel := context.WithTimeout(ctx, s.u.checkTimeout)
	ok, err := s.u.clubs.IsActiveMember(cctx, s.clubID, s.userID)
	cancel()
	if err != nil {
		// Nothing to tell the client: typing is only a hint, and it is not
		// passed on when the membership can't be confirmed.
		s.u.logger.Warn("typing membership check failed", zap.Error(err))
		return nil
	}
	if ok {
		// Counted only now: a failed check or a leaver doesn't use up the slot.
		s.sub.PublishTyping()
	}
	return nil
}

// typingFrom tells the client that another member is typing.
func (s *clubSocket) typingFrom(ctx context.Context, conn SocketConn, t events.TypingEvent) error {
	data, err := json.Marshal(typingPayload{MemberID: t.MemberID})
	if err != nil {
		return err
	}
	return s.send(ctx, conn, SocketMessage{Type: SocketChatTyping, Payload: data})
}
