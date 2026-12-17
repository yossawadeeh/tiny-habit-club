package usecase

import (
	"context"

	"tiny-habit-club/api/shared/utils"
)

// Stream events that are not club changes.
const (
	// StreamEventReady: the stream is live from this id on. Sent once per
	// connection, after any missed events.
	StreamEventReady = "ready"
	// StreamEventReset: the missed events can't be sent (too many, too old or
	// no longer kept): the client must reload all of the club's data (RT-S4).
	StreamEventReset = "reset"
)

// StreamWriter writes server-sent events to one client.
type StreamWriter interface {
	Event(id int64, typ string, data []byte) error
	// Comment writes an SSE comment line (heartbeat, RT-S6).
	Comment(text string) error
}

// ClubStream is one open stream, ready to run.
type ClubStream interface {
	// Run writes missed events (or reset), then ready, then live events and
	// heartbeats until ctx ends, the session or membership is no longer
	// valid, or writing fails.
	Run(ctx context.Context, w StreamWriter) error
	// Close releases the stream. Safe to call more than once.
	Close()
}

// SessionChecker validates an access token and its session (AuthUsecase).
type SessionChecker interface {
	Authenticate(ctx context.Context, accessToken string) (utils.Principal, error)
}

// ClubStreamUsecase is the club's real-time stream (F9, RT-S1–RT-S7).
type ClubStreamUsecase interface {
	// Open checks that p is an active member before anything is sent (E12,
	// CLUB_NOT_FOUND otherwise) and works out what to send first: events
	// after lastEventID, or reset. lastEventID "" = a new connection.
	Open(ctx context.Context, p utils.Principal, accessToken, clubPublicID, lastEventID string) (ClubStream, error)
	// CleanupLog deletes stream events older than 24 hours.
	CleanupLog(ctx context.Context) (int64, error)
	// RunCleanup runs CleanupLog every hour until ctx ends.
	RunCleanup(ctx context.Context)
}
