// Package events is an in-process publish/subscribe bus for things other parts
// of the server must react to (single server in MVP, PRD 7 Scale).
package events

import "sync"

// SessionsRevoked fires when sessions stop being valid (logout, password
// change). Real-time hubs (SSE/WebSocket, F9–F11) subscribe to close those
// sessions' open connections right away (US-1.2 AC4).
type SessionsRevoked struct {
	UserPublicID     string
	SessionPublicIDs []string
}

// SessionRevocations fans SessionsRevoked out to subscribers.
type SessionRevocations struct {
	mu   sync.RWMutex
	subs []func(SessionsRevoked)
}

// NewSessionRevocations returns an empty bus (one per process, via fx).
func NewSessionRevocations() *SessionRevocations { return &SessionRevocations{} }

// Subscribe registers fn. fn runs synchronously on Publish, so it must be quick
// and must not block (hand off to a goroutine/channel if needed).
func (b *SessionRevocations) Subscribe(fn func(SessionsRevoked)) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.subs = append(b.subs, fn)
}

// Publish notifies every subscriber. No-op when there is nothing revoked.
func (b *SessionRevocations) Publish(ev SessionsRevoked) {
	if len(ev.SessionPublicIDs) == 0 {
		return
	}
	b.mu.RLock()
	subs := append([]func(SessionsRevoked){}, b.subs...)
	b.mu.RUnlock()
	for _, fn := range subs {
		fn(ev)
	}
}
