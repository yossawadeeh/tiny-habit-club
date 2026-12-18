package events

import "sync"

// ChatMessage is a club's chat message, published after its commit (task 040).
// Seq orders the club's messages; Data is the message as JSON, sent as is.
type ChatMessage struct {
	ClubID uint
	Seq    int64
	Data   []byte
}

// chatBuffer is how many published messages a connection may have waiting.
// A connection further behind misses the rest and is told to catch up from
// the database (ChatGap), so a slow client never holds up the sender.
const chatBuffer = 64

// ServerStopping is the Cause of every WebSocket connection closed by
// CloseAll: the server is shutting down, so the client reconnects later.
type ServerStopping struct{}

// ClubSocketHub keeps this process's open WebSocket connections per club
// (F10/F11, task 039, ADR 0005). Every tab is its own connection, so a user
// may have several (E17). It ends connections that lose their right to stay,
// through the same buses as the SSE hub: the session revoked (logout,
// password change — SessionRevocations), the member gone (MembershipRevoked)
// or the club deleted (ClubDeleted). Chat (040) and presence (042) build on it.
type ClubSocketHub struct {
	mu     sync.Mutex
	clubs  map[uint]map[*ClubSocketSubscription]struct{}
	closed bool // after CloseAll: the server is stopping
}

// NewClubSocketHub returns an empty hub subscribed to revocations and access.
func NewClubSocketHub(revocations *SessionRevocations, access *ClubAccess) *ClubSocketHub {
	h := &ClubSocketHub{clubs: map[uint]map[*ClubSocketSubscription]struct{}{}}
	revocations.Subscribe(h.closeSessions)
	access.OnMembershipRevoked(h.closeMember)
	access.OnClubDeleted(h.closeClub)
	return h
}

// ClubSocketSubscription is one open WebSocket connection to a club.
type ClubSocketSubscription struct {
	hub       *ClubSocketHub
	clubID    uint
	userID    uint
	sessionID string
	closed    chan struct{}
	closeOnce sync.Once
	cause     any // set once, before closed is closed
	chat      chan ChatMessage
	chatGap   chan struct{} // 1 slot: messages were dropped since the last read
}

// Subscribe registers a connection to clubID opened by userID with session
// sessionPublicID. After CloseAll it returns a subscription that is already
// closed (cause ServerStopping), so a quick reconnect can't hold up shutdown.
func (h *ClubSocketHub) Subscribe(clubID, userID uint, sessionPublicID string) *ClubSocketSubscription {
	s := &ClubSocketSubscription{hub: h, clubID: clubID, userID: userID, sessionID: sessionPublicID,
		closed: make(chan struct{}), chat: make(chan ChatMessage, chatBuffer), chatGap: make(chan struct{}, 1)}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		s.closeOnce.Do(func() {
			s.cause = ServerStopping{}
			close(s.closed)
		})
		return s
	}
	if h.clubs[clubID] == nil {
		h.clubs[clubID] = map[*ClubSocketSubscription]struct{}{}
	}
	h.clubs[clubID][s] = struct{}{}
	return s
}

// Connections is how many connections to clubID are open.
func (h *ClubSocketHub) Connections(clubID uint) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.clubs[clubID])
}

// PublishChat hands a committed chat message to every open connection of its
// club without waiting: one whose buffer is full is told on ChatGap instead.
// Publishes may arrive out of seq order (they run after separate commits);
// readers put them in order by seq.
func (h *ClubSocketHub) PublishChat(m ChatMessage) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for s := range h.clubs[m.ClubID] {
		select {
		case s.chat <- m:
		default:
			select {
			case s.chatGap <- struct{}{}:
			default:
			}
		}
	}
}

// CloseAll ends every connection and refuses new ones (server shutdown).
func (h *ClubSocketHub) CloseAll() {
	h.mu.Lock()
	h.closed = true
	h.mu.Unlock()
	for _, s := range h.matching(func(*ClubSocketSubscription) bool { return true }) {
		s.closeWith(ServerStopping{})
	}
}

func (h *ClubSocketHub) closeSessions(ev SessionsRevoked) {
	revoked := make(map[string]bool, len(ev.SessionPublicIDs))
	for _, id := range ev.SessionPublicIDs {
		revoked[id] = true
	}
	for _, s := range h.matching(func(s *ClubSocketSubscription) bool { return revoked[s.sessionID] }) {
		s.closeWith(ev)
	}
}

func (h *ClubSocketHub) closeMember(ev MembershipRevoked) {
	for _, s := range h.matching(func(s *ClubSocketSubscription) bool {
		return s.clubID == ev.ClubID && s.userID == ev.UserID
	}) {
		s.closeWith(ev)
	}
}

func (h *ClubSocketHub) closeClub(ev ClubDeleted) {
	for _, s := range h.matching(func(s *ClubSocketSubscription) bool { return s.clubID == ev.ClubID }) {
		s.closeWith(ev)
	}
}

func (h *ClubSocketHub) matching(keep func(*ClubSocketSubscription) bool) []*ClubSocketSubscription {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []*ClubSocketSubscription
	for _, subs := range h.clubs {
		for s := range subs {
			if keep(s) {
				out = append(out, s)
			}
		}
	}
	return out
}

// Chat delivers the club's chat messages published while subscribed.
func (s *ClubSocketSubscription) Chat() <-chan ChatMessage { return s.chat }

// ChatGap gets a value when published messages were dropped because Chat was
// full: read the missing ones from the database.
func (s *ClubSocketSubscription) ChatGap() <-chan struct{} { return s.chatGap }

// Closed is closed when the connection must end.
func (s *ClubSocketSubscription) Closed() <-chan struct{} { return s.closed }

// Cause tells, once Closed is closed, why: MembershipRevoked or ClubDeleted
// (the client is told, then the connection closes), SessionsRevoked (logout,
// password change) or ServerStopping. nil while open and for a plain Close.
func (s *ClubSocketSubscription) Cause() any {
	select {
	case <-s.closed:
		return s.cause
	default:
		return nil
	}
}

// Close unsubscribes. Safe to call more than once.
func (s *ClubSocketSubscription) Close() { s.closeWith(nil) }

// closeWith unsubscribes with cause; only the first close counts.
func (s *ClubSocketSubscription) closeWith(cause any) {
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
