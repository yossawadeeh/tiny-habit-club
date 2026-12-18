package models

import "time"

// ChatMessage mirrors table chat_messages: one message of a club's chat room
// (task 040, US-10.1). Seq orders the club's messages as the server received
// them; ClientMsgID is the sender client's own id for it (RT-W3, E9).
type ChatMessage struct {
	ID          uint `gorm:"primaryKey"`
	ClubID      uint
	Seq         int64
	UserID      uint
	ClientMsgID string
	Body        string
	CreatedAt   time.Time
}
