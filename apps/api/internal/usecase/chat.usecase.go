package usecase

import "context"

const (
	// ChatPageSize is how many messages a history page has (US-10.1 AC8).
	ChatPageSize = 50
	// ChatBodyMaxChars: a message is 1–1,000 characters (graphemes, like the
	// check-in message) after trimming (US-10.1 AC2).
	ChatBodyMaxChars = 1000
	// ChatBodyMaxBytes also bounds a message's UTF-8 size: a grapheme can be
	// many bytes (emoji with modifiers, combining marks), and a chat.send must
	// stay under the socket's 64 KB read limit. Over it: CHAT_MESSAGE_LENGTH,
	// like over 1,000 characters.
	ChatBodyMaxBytes = 16 * 1024
	// chatClientIDMaxLen bounds the client's id of a message (RT-W3).
	chatClientIDMaxLen = 64
)

// ChatSender is who sent a message, as they are now: current name and
// picture (US-10.1 AC3, E11), HasLeft when no longer a member (AC11, US-5.1 AC4).
type ChatSender struct {
	ID          string  `json:"id"`
	DisplayName string  `json:"displayName"`
	AvatarURL   *string `json:"avatarUrl"`
	HasLeft     bool    `json:"hasLeft"`
}

// ChatMessage is one chat message as the client gets it, the same on the
// WebSocket (chat.ack, chat.message) and in the history API.
type ChatMessage struct {
	// Seq orders the club's messages as the server received them (AC5).
	Seq int64 `json:"seq"`
	// ClientMsgID is the sender client's id for it (RT-W3).
	ClientMsgID string `json:"clientMsgId"`
	Body        string `json:"body"`
	// SentAt is when the server received it, RFC 3339 in the server's timezone.
	SentAt string     `json:"sentAt"`
	Sender ChatSender `json:"sender"`
}

// ChatPage is one page of the history, oldest first. NextBefore (0 = none)
// is the before= of the next, older page.
type ChatPage struct {
	Items      []ChatMessage
	NextBefore int64
}

// ChatUsecase is the club's chat room (F10, task 040, US-10.1).
type ChatUsecase interface {
	// History returns the latest ChatPageSize messages with seq < before
	// (the latest page when before is empty) for an active member: every
	// message of the club, from before they joined too (E13). CLUB_NOT_FOUND
	// otherwise, CHAT_CURSOR_INVALID for a bad before.
	History(ctx context.Context, userID uint, clubPublicID, before string) (*ChatPage, error)
	// Send stores the message of userID in clubID and, after the commit,
	// publishes it to the club's WebSockets (RT-W5). The membership is checked
	// again under the club's lock (RT-W2): someone who left gets
	// CLUB_NOT_FOUND and nothing is written. The same clientMsgID again
	// returns the first message and stores nothing (RT-W3, E9).
	// CHAT_MESSAGE_LENGTH for a body of 0 or over 1,000 characters,
	// CHAT_MESSAGE_ID_INVALID for a bad clientMsgID.
	Send(ctx context.Context, clubID, userID uint, clientMsgID, body string) (*ChatMessage, error)
	// After returns up to limit messages of clubID with seq > afterSeq,
	// oldest first (RT-W6). The caller has checked the membership.
	After(ctx context.Context, clubID uint, afterSeq int64, limit int) ([]ChatMessage, error)
	// LastSeq returns clubID's latest seq, 0 before the first message.
	LastSeq(ctx context.Context, clubID uint) (int64, error)
}
