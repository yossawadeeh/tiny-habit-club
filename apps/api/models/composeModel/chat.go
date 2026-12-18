package composeModel

import "time"

// ChatMessageRow is a chat message with its sender as they are now: current
// name and picture (US-10.1 AC3, E11), and whether they are still a member
// (US-10.1 AC11, US-5.1 AC4).
type ChatMessageRow struct {
	Seq         int64
	ClientMsgID string
	Body        string
	CreatedAt   time.Time
	Sender      ActivityActor
}
