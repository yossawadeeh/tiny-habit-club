package events

import "sync"

// RevokeReason says how a member lost access to a club.
type RevokeReason string

const (
	// RevokeLeft: the member left (US-5.1).
	RevokeLeft RevokeReason = "left"
	// RevokeRemoved: the owner removed them (US-5.2).
	RevokeRemoved RevokeReason = "removed"
)

// MembershipRevoked fires after the transaction that ended UserID's
// membership of ClubID commits. Real-time connections of that user to that
// club must end at once (US-5.1 AC3, US-5.2 AC2, RT-S5): the SSE hub (task
// 049) and the WebSocket hub (task 039) both subscribe. IDs are internal.
type MembershipRevoked struct {
	ClubID uint
	UserID uint
	Reason RevokeReason
}

// ClubDeleted fires after the transaction that deleted ClubID commits. Every
// real-time connection to the club must end at once (US-5.3 AC3, E6). The
// club's rows are gone by then, so nothing about it can be read back.
type ClubDeleted struct {
	ClubID uint
}

// ClubAccess fans MembershipRevoked and ClubDeleted out to subscribers
// (one bus per process, via fx; single server in MVP, PRD 7).
type ClubAccess struct {
	mu      sync.RWMutex
	revoked []func(MembershipRevoked)
	deleted []func(ClubDeleted)
}

// NewClubAccess returns an empty bus.
func NewClubAccess() *ClubAccess { return &ClubAccess{} }

// OnMembershipRevoked registers fn. Subscribers run synchronously on
// Publish, so they must be quick and must not block.
func (b *ClubAccess) OnMembershipRevoked(fn func(MembershipRevoked)) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.revoked = append(b.revoked, fn)
}

// OnClubDeleted registers fn (same rules as OnMembershipRevoked).
func (b *ClubAccess) OnClubDeleted(fn func(ClubDeleted)) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.deleted = append(b.deleted, fn)
}

// PublishMembershipRevoked notifies every subscriber. Call after the commit.
func (b *ClubAccess) PublishMembershipRevoked(ev MembershipRevoked) {
	b.mu.RLock()
	subs := append([]func(MembershipRevoked){}, b.revoked...)
	b.mu.RUnlock()
	for _, fn := range subs {
		fn(ev)
	}
}

// PublishClubDeleted notifies every subscriber. Call after the commit.
func (b *ClubAccess) PublishClubDeleted(ev ClubDeleted) {
	b.mu.RLock()
	subs := append([]func(ClubDeleted){}, b.deleted...)
	b.mu.RUnlock()
	for _, fn := range subs {
		fn(ev)
	}
}
