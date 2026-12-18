package responseForm

// ChatSenderResponse is who sent a message, as they are now: current name and
// picture (US-10.1 AC3, E11); HasLeft: no longer a member ("ออกจาก Club แล้ว",
// AC11, US-5.1 AC4). Whether it is me: compare id with the session's user.
type ChatSenderResponse struct {
	ID          string  `json:"id" example:"01JD2X3Y4Z5A6B7C8D9E0F1G2H"`
	DisplayName string  `json:"displayName" example:"มายด์"`
	AvatarURL   *string `json:"avatarUrl" description:"Short-lived presigned URL; null without a picture"`
	HasLeft     bool    `json:"hasLeft"`
}

// ChatMessageResponse is one chat message, the same here and on the
// WebSocket (chat.ack, chat.message payloads, task 040).
type ChatMessageResponse struct {
	// Seq orders the club's messages as the server received them (US-10.1 AC5).
	Seq int64 `json:"seq" example:"42"`
	// ClientMsgID is the sender client's id for it (RT-W3).
	ClientMsgID string `json:"clientMsgId" example:"5b0e7a52-1d1c-4f7e-9d0a-3f6f1b2c4d5e"`
	// Body is plain text: a URL is not a link (US-10.1 AC2).
	Body   string             `json:"body" example:"กำลังจะออกไปเลย 5 นาที! 💨"`
	SentAt string             `json:"sentAt" example:"2026-11-25T07:03:00+07:00"`
	Sender ChatSenderResponse `json:"sender"`
}

// ChatPageResponse is one page of the club's chat history, oldest first (US-10.1 AC8).
type ChatPageResponse struct {
	Items []ChatMessageResponse `json:"items"`
	// NextBefore is the before= of the next (older) page; null when there is none.
	NextBefore *string `json:"nextBefore" example:"42"`
}
