package utils

import "time"

// Clock is the single source of "now" for business logic. Inject it instead of
// calling time.Now() so tests can control time (streaks, lockouts, sessions).
type Clock interface {
	Now() time.Time
}

// SystemClock returns the real current time.
type SystemClock struct{}

// Now returns time.Now().
func (SystemClock) Now() time.Time { return time.Now() }

// NewSystemClock returns the production Clock.
func NewSystemClock() Clock { return SystemClock{} }

// FixedClock always returns T. For tests.
type FixedClock struct{ T time.Time }

// Now returns the fixed time.
func (c *FixedClock) Now() time.Time { return c.T }

// Advance moves the fixed clock forward by d.
func (c *FixedClock) Advance(d time.Duration) { c.T = c.T.Add(d) }

// DateIn returns the calendar day containing t in loc, as midnight in loc.
// The system's "today" is always computed in the server timezone (PRD BR-T),
// never from the client's clock.
func DateIn(t time.Time, loc *time.Location) time.Time {
	local := t.In(loc)
	y, m, d := local.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, loc)
}

// Today returns today's date (midnight) in loc according to clock.
func Today(clock Clock, loc *time.Location) time.Time {
	return DateIn(clock.Now(), loc)
}
