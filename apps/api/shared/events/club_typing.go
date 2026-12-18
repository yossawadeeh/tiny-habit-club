package events

import "time"

// Typing (task 041, F10, US-10.1 AC10, RT-W12): who is typing in a club's
// chat. It is ephemeral: it lives only in these channels, is never stored,
// never replayed and never numbered. The hub only limits how often a member
// may send it and fans it out to the others; the receiver's own timer ends it.

// TypingInterval is the least time between two typing signals of one member
// of a club that are passed on (RT-W12), whichever tab they come from.
const TypingInterval = 3 * time.Second

// typingBuffer is how many typing signals a connection may have waiting. A
// full one drops the rest, there is nothing to catch up on.
const typingBuffer = 16

// TypingEvent says MemberID (a user's public id) is typing in ClubID.
type TypingEvent struct {
	ClubID   uint
	MemberID string
}

// Typing delivers the typing of the club's other members while subscribed.
func (s *ClubSocketSubscription) Typing() <-chan TypingEvent { return s.typing }

// open tells whether s is still subscribed. Under mu.
func (s *ClubSocketSubscription) open() bool {
	_, ok := s.hub.clubs[s.clubID][s]
	return ok
}

// AllowTyping tells whether this connection's member may send typing now, and
// counts it if so: at most one per TypingInterval per member of a club, from
// all their tabs together (RT-W12). A closed connection may not.
func (s *ClubSocketSubscription) AllowTyping() bool {
	h := s.hub
	h.mu.Lock()
	defer h.mu.Unlock()
	if !s.open() {
		return false
	}
	now := h.now()
	if at, ok := h.typingAt[s.clubID][s.userID]; ok && now.Sub(at) < TypingInterval {
		return false
	}
	if h.typingAt[s.clubID] == nil {
		h.typingAt[s.clubID] = map[uint]time.Time{}
	}
	// Forget the ones whose interval is over, so the map never outgrows the
	// members currently typing.
	for id, at := range h.typingAt[s.clubID] {
		if now.Sub(at) >= TypingInterval {
			delete(h.typingAt[s.clubID], id)
		}
	}
	h.typingAt[s.clubID][s.userID] = now
	return true
}

// ClearTyping lets the member's next typing through at once: they sent their
// message, so the one after it is a new one.
func (s *ClubSocketSubscription) ClearTyping() {
	h := s.hub
	h.mu.Lock()
	defer h.mu.Unlock()
	h.forgetTyping(s.clubID, s.userID)
}

// PublishTyping hands "this member is typing" to every open connection of the
// club that is not one of the same member's, without waiting. Does nothing
// once s is closed.
func (s *ClubSocketSubscription) PublishTyping() {
	h := s.hub
	h.mu.Lock()
	defer h.mu.Unlock()
	if !s.open() {
		return
	}
	ev := TypingEvent{ClubID: s.clubID, MemberID: s.memberID}
	for o := range h.clubs[s.clubID] {
		if o.userID == s.userID {
			continue
		}
		select {
		case o.typing <- ev:
		default:
		}
	}
}

// forgetTyping drops a member's typing limit. Under mu.
func (h *ClubSocketHub) forgetTyping(clubID, userID uint) {
	delete(h.typingAt[clubID], userID)
	if len(h.typingAt[clubID]) == 0 {
		delete(h.typingAt, clubID)
	}
}
