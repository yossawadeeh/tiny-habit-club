package usecase

import (
	"context"
	"encoding/json"

	"tiny-habit-club/api/shared/utils"
)

// SocketMessage is every message on a club's WebSocket, both ways (ADR 0005):
// type says what it is, id ties a reply to a request (client-made, RT-W3) or
// names a stored item, payload is type-specific JSON.
type SocketMessage struct {
	Type    string          `json:"type"`
	ID      string          `json:"id,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// Socket message types of task 039, chat (040), presence (042) and typing
// (041).
const (
	// SocketPing (client → server) asks for a SocketPong with the same id: the
	// browser can't see protocol pings, so this is how it checks the server is
	// still there (RT-W7).
	SocketPing = "ping"
	SocketPong = "pong"
	// SocketError (server → client): the message with this id was not
	// understood. payload {code}.
	SocketError = "error"

	// SocketChatSend (client → server): id is the client's own id for the
	// message (RT-W3), payload {body}. Answered with SocketChatAck (same id,
	// payload the stored message) or SocketError (same id, payload {code}:
	// CHAT_MESSAGE_LENGTH, CHAT_MESSAGE_ID_INVALID, CLUB_NOT_FOUND, INTERNAL).
	// Sending the same id again gets the ack of the first message (E9).
	SocketChatSend = "chat.send"
	SocketChatAck  = "chat.ack"
	// SocketChatResume (client → server): payload {afterSeq}, the seq of the
	// last message the client has (0 = none). The messages after it come as
	// SocketChatMessage in seq order, then new ones live, each once (RT-W6,
	// E8). Nothing comes before it. More than chatResumeMax missed: one
	// SocketChatResync instead.
	SocketChatResume = "chat.resume"
	// SocketChatMessage (server → client): id is the message's seq, payload
	// the message. Every member's connections get every message, the sender's
	// too, in seq order without gaps since the resume.
	SocketChatMessage = "chat.message"
	// SocketChatResync (server → client): too much was missed. Reload the
	// latest history page and resume from its last seq.
	SocketChatResync = "chat.resync"

	// SocketChatTyping (client → server, task 041): the member is typing; no
	// id, no payload, no answer. The server passes it on, at most once per 3 s
	// per member (RT-W12, extra ones are dropped), as SocketChatTyping with
	// payload {memberId} to the other members' connections, never to the
	// typer's own. It is ephemeral: not stored, not replayed on resume, not
	// numbered. A member no longer in the club is ignored. Receivers end it
	// themselves after 5 s without another, or when a message from that member
	// or their going offline arrives (US-10.1 AC10).
	SocketChatTyping = "chat.typing"

	// SocketPresenceSync (client → server, task 042): send right after the
	// connection opens. Answered with SocketPresenceSnapshot, then the
	// changes after it as SocketPresenceOnline / SocketPresenceOffline, each
	// once (none come before it). A connection too far behind gets another
	// snapshot.
	SocketPresenceSync = "presence.sync"
	// SocketPresenceSnapshot (server → client): payload {members: [{memberId,
	// online, lastSeenAt}]}, every active member of the club. A member is
	// online while one of their connections to the club is open, whatever
	// the number of tabs or devices (RT-W8, E17). lastSeenAt is null while
	// online or never seen.
	SocketPresenceSnapshot = "presence.snapshot"
	// SocketPresenceOnline (server → client): payload {memberId}.
	SocketPresenceOnline = "presence.online"
	// SocketPresenceOffline (server → client): payload {memberId, lastSeenAt}
	// (RT-W13). lastSeenAt null: they are no longer a member (left, removed),
	// drop them (RT-W9).
	SocketPresenceOffline = "presence.offline"
)

// SocketCloseCode is a WebSocket close status. The 44xx codes mirror the HTTP
// status the same refusal gets before the upgrade, so the client handles both
// alike (ADR 0005).
type SocketCloseCode int

const (
	// SocketCloseNormal: the connection is no longer needed.
	SocketCloseNormal SocketCloseCode = 1000
	// SocketCloseGoingAway: the server is stopping: reconnect later.
	SocketCloseGoingAway SocketCloseCode = 1001
	// SocketCloseUnsupported: a binary message (only JSON text is spoken).
	SocketCloseUnsupported SocketCloseCode = 1003
	// SocketCloseInternal: the server couldn't check the session or the
	// membership: reconnect later.
	SocketCloseInternal SocketCloseCode = 1011
	// SocketCloseSession: the session is no longer valid (logout, password
	// change, admin reset, access token expired): refresh it and reconnect,
	// else log in again (RT-W10, E7).
	SocketCloseSession SocketCloseCode = 4401
	// SocketClosePasswordChange: a new password must be set first (US-12.1 AC4).
	SocketClosePasswordChange SocketCloseCode = 4403
	// SocketCloseGone: not a member of the club any more, or it was deleted.
	// access.revoked or club.deleted comes first when the server knows why
	// (RT-W9). Don't reconnect: it would get 404.
	SocketCloseGone SocketCloseCode = 4404
)

// SocketConn is one upgraded WebSocket connection (the handler adapts the
// library's; tests use a fake).
type SocketConn interface {
	// Read blocks for the next text message.
	Read(ctx context.Context) ([]byte, error)
	// Write sends a text message; ctx bounds how long it may take.
	Write(ctx context.Context, data []byte) error
	// Ping sends a ping and waits for its pong.
	Ping(ctx context.Context) error
	// Close sends a close frame and waits briefly for the peer's.
	Close(code SocketCloseCode, reason string) error
	// CloseNow drops the connection without a close handshake.
	CloseNow() error
}

// ClubSocket is one accepted connection, ready to run.
type ClubSocket interface {
	// Run answers the client and keeps the connection alive until it ends:
	// the client leaves or stops answering pings, the session or membership
	// is no longer valid, or the server stops. It always closes conn.
	Run(ctx context.Context, conn SocketConn) error
	// Close releases the connection's subscription. Safe to call more than once.
	Close()
}

// ClubSocketUsecase is the club's WebSocket connection (F10/F11, task 039,
// RT-W1, RT-W2, RT-W7, RT-W9, RT-W10).
type ClubSocketUsecase interface {
	// Open checks that p is an active member before the upgrade (E12,
	// CLUB_NOT_FOUND otherwise, the same as a missing club).
	Open(ctx context.Context, p utils.Principal, accessToken, clubPublicID string) (ClubSocket, error)
	// Shutdown closes every connection (SocketCloseGoingAway), refuses new
	// ones and waits, until ctx ends, for them to finish closing.
	Shutdown(ctx context.Context)
}
