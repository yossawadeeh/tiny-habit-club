package responseForm

// ClubSocketMessage documents every WebSocket message, both ways: JSON text
// frames {type, id, payload} (ADR 0005). Client → server: ping (id of the
// client's choosing) → pong with the same id. Server → client: pong; error
// (id of the message not understood or refused, payload {code});
// access.revoked (payload {reason: left|removed}) and club.deleted (payload
// {}), each followed by close 4404.
//
// Chat (task 040): chat.resume (client, payload {afterSeq}: the last seq the
// client has, 0 = none) starts chat delivery: the messages after it, then new
// ones, each once and in seq order, as chat.message (id = seq, payload a
// ChatMessageResponse), the sender's own included (RT-W6, E8). Nothing comes
// before it; more than 100 missed gets chat.resync (payload {}) instead:
// reload the latest history page and resume from it. chat.send (client, id =
// the client's own id for the message, 1–64 of A–Z a–z 0–9 - _, payload
// {body}) → chat.ack (same id, payload the stored ChatMessageResponse) or
// error (same id, code CHAT_MESSAGE_LENGTH | CHAT_MESSAGE_ID_INVALID |
// CLUB_NOT_FOUND | INTERNAL). The same id again gets the first message's ack
// and stores nothing (RT-W3, E9).
//
// Typing (task 041): chat.typing (client, no id, no payload, no answer) says
// the member is typing; the server passes it on at most once per 3 s per
// member (RT-W12) as chat.typing with payload {memberId} to the other
// members' connections, never to the typer's own. It is not stored, not
// replayed on chat.resume and not numbered; the receiver ends it after 5 s
// or when that member's message arrives (US-10.1 AC10). Presence (042) adds
// its own types.
type ClubSocketMessage struct {
	Type    string             `json:"type" example:"pong"`
	ID      string             `json:"id,omitempty" example:"c-1734500000-1" description:"Set by the client on its messages (RT-W3); replies carry it back. chat.message: the seq"`
	Payload *ClubSocketPayload `json:"payload,omitempty"`
}

// ClubSocketPayload lists the payload fields of the socket's messages.
type ClubSocketPayload struct {
	Code     string `json:"code,omitempty" enum:"BAD_MESSAGE,UNSUPPORTED_MESSAGE,CHAT_MESSAGE_LENGTH,CHAT_MESSAGE_ID_INVALID,CLUB_NOT_FOUND,INTERNAL" description:"error only"`
	Reason   string `json:"reason,omitempty" enum:"left,removed" description:"access.revoked only: you left (maybe in another tab) or the owner removed you"`
	AfterSeq *int64 `json:"afterSeq,omitempty" description:"chat.resume only"`
	MemberID string `json:"memberId,omitempty" description:"chat.typing from the server only: the member typing"`
	// chat.ack and chat.message carry a whole message; chat.send only its
	// body (1–1,000 characters after trimming).
	*ChatMessageResponse
}
