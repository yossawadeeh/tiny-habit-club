package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"go.uber.org/zap"

	"tiny-habit-club/api/shared/events"
)

// errPresenceRead: the members' last seen could not be read; the connection
// closes with 1011 and the client asks again after reconnecting.
var errPresenceRead = errors.New("presence read failed")

// PresenceMember is one member in a presence.snapshot (task 042). LastSeenAt
// (RFC 3339, the server's timezone) is when their last connection to the
// club closed, null while online or never seen.
type PresenceMember struct {
	MemberID   string  `json:"memberId"`
	Online     bool    `json:"online"`
	LastSeenAt *string `json:"lastSeenAt"`
}

type presenceSnapshot struct {
	Members []PresenceMember `json:"members"`
}

type presenceOnline struct {
	MemberID string `json:"memberId"`
}

type presenceOffline struct {
	MemberID   string  `json:"memberId"`
	LastSeenAt *string `json:"lastSeenAt"`
}

// presenceSync answers presence.sync with the club's presence: its active
// members (left ones are not there, RT-W9), online per the hub, else last
// seen per the hub or the database, whichever is later (a write may not have
// landed yet). It was subscribed before the snapshot, so changes numbered
// after the snapshot's version follow it, each once.
func (s *clubSocket) presenceSync(ctx context.Context, conn SocketConn) error {
	version, live := s.u.hub.PresenceSnapshot(s.clubID)
	rctx, cancel := context.WithTimeout(ctx, s.u.checkTimeout)
	defer cancel()
	members, err := s.u.presence.ActiveMembers(rctx, s.clubID)
	if err != nil {
		s.u.logger.Error("presence snapshot failed", zap.Error(err))
		return errPresenceRead
	}
	out := presenceSnapshot{Members: make([]PresenceMember, 0, len(members))}
	for _, m := range members {
		st := live[m.PublicID]
		pm := PresenceMember{MemberID: m.PublicID, Online: st.Online}
		if !st.Online {
			seen := st.LastSeenAt
			if m.LastSeenAt != nil && m.LastSeenAt.After(seen) {
				seen = *m.LastSeenAt
			}
			pm.LastSeenAt = s.u.formatSeen(seen)
		}
		out.Members = append(out.Members, pm)
	}
	data, err := json.Marshal(out)
	if err != nil {
		return err
	}
	if err := s.send(ctx, conn, SocketMessage{Type: SocketPresenceSnapshot, Payload: data}); err != nil {
		return err
	}
	s.presenceSynced, s.presenceVersion = true, version
	return nil
}

// presenceChanged passes on a change that came after the snapshot.
func (s *clubSocket) presenceChanged(ctx context.Context, conn SocketConn, c events.PresenceChange) error {
	if !s.presenceSynced || c.Version <= s.presenceVersion {
		return nil
	}
	s.presenceVersion = c.Version
	var m SocketMessage
	var err error
	switch {
	case c.Online:
		m.Type = SocketPresenceOnline
		m.Payload, err = json.Marshal(presenceOnline{MemberID: c.MemberID})
	case c.Left:
		m.Type = SocketPresenceOffline
		m.Payload, err = json.Marshal(presenceOffline{MemberID: c.MemberID})
	default:
		m.Type = SocketPresenceOffline
		m.Payload, err = json.Marshal(presenceOffline{MemberID: c.MemberID, LastSeenAt: s.u.formatSeen(c.LastSeenAt)})
	}
	if err != nil {
		return err
	}
	return s.send(ctx, conn, m)
}

// presenceResync sends a fresh snapshot after changes were dropped.
func (s *clubSocket) presenceResync(ctx context.Context, conn SocketConn) error {
	if !s.presenceSynced {
		return nil
	}
	return s.presenceSync(ctx, conn)
}

func (u *clubSocketUsecase) formatSeen(t time.Time) *string {
	if t.IsZero() {
		return nil
	}
	v := t.In(u.loc).Format(time.RFC3339)
	return &v
}

// storeLastSeen writes a member's last seen (RT-W13) off the hub's lock: the
// hub calls it under its lock, so it only starts the write.
func (u *clubSocketUsecase) storeLastSeen(ls events.LastSeen) {
	u.writes.Add(1)
	go func() {
		defer u.writes.Done()
		ctx, cancel := context.WithTimeout(context.Background(), u.checkTimeout)
		defer cancel()
		if err := u.presence.SetLastSeen(ctx, ls.ClubID, ls.UserID, ls.At); err != nil {
			u.logger.Error("storing last seen failed", zap.Error(err))
		}
	}()
}
