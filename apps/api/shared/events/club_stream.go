package events

import (
	"encoding/json"
	"sync"
)

// ClubEvent is one event of a club's real-time stream (F9, task 020). It is
// published after the transaction that wrote it to club_stream_events commits.
type ClubEvent struct {
	ClubID uint
	Seq    int64 // per club, in commit order (RT-S3)
	Type   string
	Data   json.RawMessage
}

// streamBuffer is how many events a stream may fall behind before it is told
// it lagged (it then reads what it missed from the log).
const streamBuffer = 64

// ClubStreamHub fans club events out to the open SSE streams of this process
// (single server in MVP, PRD 7). Every tab is its own subscription, so all
// tabs of a user get every event (E17).
type ClubStreamHub struct {
	mu     sync.Mutex
	clubs  map[uint]map[*ClubSubscription]struct{}
	closed bool // after CloseAll: the server is stopping
}

// NewClubStreamHub returns an empty hub that closes a session's streams as
// soon as the session is revoked (logout, password change — US-1.2 AC4), a
// member's streams of a club as soon as they leave or are removed, and every
// stream of a club as soon as it is deleted (RT-S5, task 049).
func NewClubStreamHub(revocations *SessionRevocations, access *ClubAccess) *ClubStreamHub {
	h := &ClubStreamHub{clubs: map[uint]map[*ClubSubscription]struct{}{}}
	revocations.Subscribe(h.closeSessions)
	access.OnMembershipRevoked(h.closeMember)
	access.OnClubDeleted(h.closeClub)
	return h
}

// ClubSubscription is one open stream.
type ClubSubscription struct {
	hub       *ClubStreamHub
	clubID    uint
	userID    uint
	sessionID string
	events    chan ClubEvent
	lagged    chan struct{}
	closed    chan struct{}
	closeOnce sync.Once
	cause     any // set once, before closed is closed
}

// Subscribe registers a stream of clubID opened by userID with session
// sessionPublicID.
func (h *ClubStreamHub) Subscribe(clubID, userID uint, sessionPublicID string) *ClubSubscription {
	s := &ClubSubscription{
		hub: h, clubID: clubID, userID: userID, sessionID: sessionPublicID,
		events: make(chan ClubEvent, streamBuffer), lagged: make(chan struct{}, 1), closed: make(chan struct{}),
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		// The server is stopping: a quick reconnect must not hold up its
		// graceful shutdown.
		s.closeOnce.Do(func() { close(s.closed) })
		return s
	}
	if h.clubs[clubID] == nil {
		h.clubs[clubID] = map[*ClubSubscription]struct{}{}
	}
	h.clubs[clubID][s] = struct{}{}
	return s
}

// Publish hands ev to every stream of its club. It never blocks: a stream
// whose buffer is full gets a Lagged signal instead.
func (h *ClubStreamHub) Publish(ev ClubEvent) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for s := range h.clubs[ev.ClubID] {
		select {
		case s.events <- ev:
		default:
			select {
			case s.lagged <- struct{}{}:
			default:
			}
		}
	}
}

// CloseAll ends every stream and refuses new ones (server shutdown).
func (h *ClubStreamHub) CloseAll() {
	h.mu.Lock()
	h.closed = true
	h.mu.Unlock()
	for _, s := range h.matching(func(*ClubSubscription) bool { return true }) {
		s.Close()
	}
}

func (h *ClubStreamHub) closeSessions(ev SessionsRevoked) {
	revoked := make(map[string]bool, len(ev.SessionPublicIDs))
	for _, id := range ev.SessionPublicIDs {
		revoked[id] = true
	}
	for _, s := range h.matching(func(s *ClubSubscription) bool { return revoked[s.sessionID] }) {
		s.Close()
	}
}

func (h *ClubStreamHub) closeMember(ev MembershipRevoked) {
	for _, s := range h.matching(func(s *ClubSubscription) bool { return s.clubID == ev.ClubID && s.userID == ev.UserID }) {
		s.closeWith(ev)
	}
}

func (h *ClubStreamHub) closeClub(ev ClubDeleted) {
	for _, s := range h.matching(func(s *ClubSubscription) bool { return s.clubID == ev.ClubID }) {
		s.closeWith(ev)
	}
}

func (h *ClubStreamHub) matching(keep func(*ClubSubscription) bool) []*ClubSubscription {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []*ClubSubscription
	for _, subs := range h.clubs {
		for s := range subs {
			if keep(s) {
				out = append(out, s)
			}
		}
	}
	return out
}

// Events delivers the club's events in publish order (which may differ from
// seq order: the reader must check Seq).
func (s *ClubSubscription) Events() <-chan ClubEvent { return s.events }

// Lagged fires when events were dropped because the stream fell behind.
func (s *ClubSubscription) Lagged() <-chan struct{} { return s.lagged }

// Closed is closed when the stream must end (its session was revoked, its
// user lost access to the club, the club was deleted, the server is
// stopping, or Close was called).
func (s *ClubSubscription) Closed() <-chan struct{} { return s.closed }

// Cause tells, once Closed is closed, why the stream lost access: a
// MembershipRevoked or a ClubDeleted, which the client must be told. nil for
// any other close (session revoked, server stopping, Close).
func (s *ClubSubscription) Cause() any {
	select {
	case <-s.closed:
		return s.cause
	default:
		return nil
	}
}

// Close unsubscribes. Safe to call more than once.
func (s *ClubSubscription) Close() { s.closeWith(nil) }

// closeWith unsubscribes with cause; only the first close counts.
func (s *ClubSubscription) closeWith(cause any) {
	s.closeOnce.Do(func() {
		s.cause = cause
		h := s.hub
		h.mu.Lock()
		delete(h.clubs[s.clubID], s)
		if len(h.clubs[s.clubID]) == 0 {
			delete(h.clubs, s.clubID)
		}
		h.mu.Unlock()
		close(s.closed)
	})
}
