package events

import "time"

// Presence (task 042, F11, US-11.1, RT-W7, RT-W8, RT-W13, E17): a member is
// online in a club while at least one of their connections to it is open,
// however many tabs or devices (RT-W8). The hub counts connections per
// (club, user) under its lock, numbers every change per club (Version) and
// hands it to every connection of the club, as it does chat.

// PresenceGrace is how long a member whose last connection closed stays
// online: a reconnect within it (a refresh, or the 4401 close of an expired
// access token every 15 minutes) changes nothing, so dots don't flicker and
// the last seen isn't moved. Closing the last tab still turns offline well
// within 30 s (US-11.1 AC3); a connection dropped for not answering pings
// (already silent that long) turns offline at once.
const PresenceGrace = 10 * time.Second

// presenceBuffer is how many presence changes a connection may have waiting;
// one further behind is told on PresenceGap and gets a fresh snapshot.
const presenceBuffer = 64

// PresenceChange is one member of a club going online or offline. Version
// counts the club's changes: a snapshot taken at version v already has every
// change up to v. Offline carries when they were last seen; Left means they
// are no longer a member (left, removed, club deleted) and drop out of the
// list at once, with no last seen (RT-W9).
type PresenceChange struct {
	ClubID     uint
	Version    uint64
	MemberID   string
	Online     bool
	Left       bool
	LastSeenAt time.Time
}

// PresenceState is a member's presence in a snapshot. LastSeenAt is zero when
// this process hasn't seen them leave (the database may know).
type PresenceState struct {
	Online     bool
	LastSeenAt time.Time
}

// LastSeen is to be stored: UserID's last connection to ClubID closed At
// (RT-W13). Only an active membership takes it; a member who left gets none.
type LastSeen struct {
	ClubID uint
	UserID uint
	At     time.Time
}

// leaving is how a connection ended, which decides what its member's
// presence does when it was their last one.
type leaving int

const (
	leaveGrace    leaving = iota // offline after PresenceGrace unless they come back
	leaveNow                     // offline at once (silent connection)
	leaveGone                    // no longer a member: out of the presence, no last seen
	leaveStopping                // server stopping: last seen now, nobody told
)

type memberPresence struct {
	memberID string
	conns    int
	online   bool
	lastSeen time.Time // when they went offline in this process
	closedAt time.Time // when the last connection closed, while in grace
	stop     func() bool
	gen      uint64 // bumped when a grace ends early, so a late timer does nothing
}

type clubPresence struct {
	version uint64
	members map[uint]*memberPresence
}

// SetPresenceTiming replaces the grace and the timer that ends it, for tests
// (nil afterFunc keeps time.AfterFunc).
func (h *ClubSocketHub) SetPresenceTiming(grace time.Duration, afterFunc func(time.Duration, func()) (stop func() bool)) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.grace = grace
	if afterFunc != nil {
		h.afterFunc = afterFunc
	}
}

func realAfterFunc(d time.Duration, f func()) func() bool { return time.AfterFunc(d, f).Stop }

// OnOffline registers fn to store a member's last seen. It runs under the
// hub's lock, so it must only hand the work off (a goroutine), never wait;
// every call happens before CloseAll returns or not at all.
func (h *ClubSocketHub) OnOffline(fn func(LastSeen)) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.onOffline = append(h.onOffline, fn)
}

// PresenceSnapshot is the club's presence as this process knows it, keyed by
// member id, and the version it is at: changes with a higher Version came
// after it. Only members who connected since the server started are in it.
func (h *ClubSocketHub) PresenceSnapshot(clubID uint) (uint64, map[string]PresenceState) {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := map[string]PresenceState{}
	cp := h.presence[clubID]
	if cp == nil {
		return 0, out
	}
	for _, p := range cp.members {
		out[p.memberID] = PresenceState{Online: p.online, LastSeenAt: p.lastSeen}
	}
	return cp.version, out
}

// Presence delivers the club's presence changes published while subscribed.
func (s *ClubSocketSubscription) Presence() <-chan PresenceChange { return s.presence }

// PresenceGap gets a value when changes were dropped because Presence was
// full: take a fresh snapshot.
func (s *ClubSocketSubscription) PresenceGap() <-chan struct{} { return s.presGap }

// connected counts s for its member, who is online from now on. Under mu.
func (h *ClubSocketHub) connected(s *ClubSocketSubscription) {
	cp := h.presence[s.clubID]
	if cp == nil {
		cp = &clubPresence{members: map[uint]*memberPresence{}}
		h.presence[s.clubID] = cp
	}
	p := cp.members[s.userID]
	if p == nil {
		p = &memberPresence{memberID: s.memberID}
		cp.members[s.userID] = p
	}
	p.conns++
	s.counted = p
	if p.stop != nil { // back within the grace: still online, nothing to tell
		p.stop()
		p.stop = nil
		p.gen++
	}
	if !p.online {
		p.online = true
		h.publishPresence(s.clubID, PresenceChange{MemberID: p.memberID, Online: true})
	}
}

// disconnected uncounts s; its member's last connection decides by how. Under mu.
func (h *ClubSocketHub) disconnected(s *ClubSocketSubscription, how leaving) {
	p := s.counted
	s.counted = nil
	if p == nil {
		return // never counted (closed before Present)
	}
	cp := h.presence[s.clubID]
	if cp == nil || cp.members[s.userID] != p {
		// The club was deleted, or the member was dropped (left, removed)
		// and this is not the presence they have now (they joined again).
		return
	}
	p.conns--
	if p.conns > 0 {
		return // another tab or device is still open (AC4, E17)
	}
	switch how {
	case leaveGone:
		h.forget(s.clubID, s.userID)
	case leaveNow:
		h.wentOffline(s.clubID, s.userID, p, h.now(), true)
	case leaveStopping:
		h.wentOffline(s.clubID, s.userID, p, h.now(), false)
	default:
		if h.closed {
			h.wentOffline(s.clubID, s.userID, p, h.now(), false)
			return
		}
		p.closedAt = h.now()
		clubID, userID, gen := s.clubID, s.userID, p.gen
		p.stop = h.afterFunc(h.grace, func() { h.graceOver(clubID, userID, gen) })
	}
}

// graceOver turns the member offline unless they came back meanwhile.
func (h *ClubSocketHub) graceOver(clubID, userID uint, gen uint64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return // CloseAll stored it already
	}
	cp := h.presence[clubID]
	if cp == nil {
		return
	}
	p := cp.members[userID]
	if p == nil || p.gen != gen || p.conns > 0 || p.stop == nil {
		return
	}
	h.wentOffline(clubID, userID, p, p.closedAt, true)
}

// wentOffline marks p offline as last seen at, tells the club when publish,
// and hands the last seen to be stored. Under mu.
func (h *ClubSocketHub) wentOffline(clubID, userID uint, p *memberPresence, at time.Time, publish bool) {
	if p.stop != nil {
		p.stop()
		p.stop = nil
	}
	p.gen++
	if !p.online {
		return
	}
	p.online, p.lastSeen = false, at
	if publish {
		h.publishPresence(clubID, PresenceChange{MemberID: p.memberID, LastSeenAt: at})
	}
	for _, fn := range h.onOffline {
		fn(LastSeen{ClubID: clubID, UserID: userID, At: at})
	}
}

// flushPending stores the last seen of members still within their grace at
// shutdown. Under mu.
func (h *ClubSocketHub) flushPending() {
	for clubID, cp := range h.presence {
		for userID, p := range cp.members {
			if p.stop != nil {
				h.wentOffline(clubID, userID, p, p.closedAt, false)
			}
		}
	}
}

// forget drops a member who is no longer one from the club's presence: no
// last seen, and the club is told they left if they were online. Under mu.
func (h *ClubSocketHub) forget(clubID, userID uint) {
	cp := h.presence[clubID]
	if cp == nil {
		return
	}
	p := cp.members[userID]
	if p == nil {
		return
	}
	if p.stop != nil {
		p.stop()
		p.stop = nil
	}
	p.gen++ // a grace timer already running for it does nothing
	delete(cp.members, userID)
	if p.online {
		h.publishPresence(clubID, PresenceChange{MemberID: p.memberID, Left: true})
	}
}

// forgetClub drops a deleted club's presence (its connections are closed).
func (h *ClubSocketHub) forgetClub(clubID uint) {
	cp := h.presence[clubID]
	if cp == nil {
		return
	}
	for _, p := range cp.members {
		if p.stop != nil {
			p.stop()
		}
	}
	delete(h.presence, clubID)
}

// publishPresence numbers c and hands it to every open connection of the club
// without waiting. Under mu.
func (h *ClubSocketHub) publishPresence(clubID uint, c PresenceChange) {
	cp := h.presence[clubID]
	cp.version++
	c.ClubID, c.Version = clubID, cp.version
	for s := range h.clubs[clubID] {
		select {
		case s.presence <- c:
		default:
			select {
			case s.presGap <- struct{}{}:
			default:
			}
		}
	}
}
