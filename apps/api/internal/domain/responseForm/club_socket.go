package responseForm

// ClubSocketMessage documents every WebSocket message, both ways: JSON text
// frames {type, id, payload} (ADR 0005). Client → server: ping (id of the
// client's choosing) → pong with the same id. Server → client: pong; error
// (id of the message not understood, payload {code: BAD_MESSAGE |
// UNSUPPORTED_MESSAGE}); access.revoked (payload {reason: left|removed}) and
// club.deleted (payload {}), each followed by close 4404. Chat (040), typing
// (041) and presence (042) add types.
type ClubSocketMessage struct {
	Type    string             `json:"type" example:"pong"`
	ID      string             `json:"id,omitempty" example:"c-1734500000-1" description:"Set by the client on its messages (RT-W3); replies carry it back"`
	Payload *ClubSocketPayload `json:"payload,omitempty"`
}

// ClubSocketPayload lists the payload fields of task 039's messages.
type ClubSocketPayload struct {
	Code   string `json:"code,omitempty" enum:"BAD_MESSAGE,UNSUPPORTED_MESSAGE" description:"error only"`
	Reason string `json:"reason,omitempty" enum:"left,removed" description:"access.revoked only: you left (maybe in another tab) or the owner removed you"`
}
