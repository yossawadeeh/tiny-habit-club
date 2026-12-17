package models

import (
	"strings"
	"time"
)

// The five reactions (US-8.1 AC2) in the order the app lists them. ❤️ is the
// heart with its emoji presentation selector (U+FE0F), as stored.
const (
	ReactionFire   = "\U0001F525" // 🔥
	ReactionClap   = "\U0001F44F" // 👏
	ReactionMuscle = "\U0001F4AA" // 💪
	ReactionHeart  = "❤️"         // ❤️
	ReactionParty  = "\U0001F389" // 🎉
)

// ReactionEmojis lists the allowed emoji, in display order. The database has
// the same list as a CHECK.
var ReactionEmojis = []string{ReactionFire, ReactionClap, ReactionMuscle, ReactionHeart, ReactionParty}

// NormalizeReactionEmoji returns the stored form of e and whether it is one
// of the five. A heart sent without the presentation selector (many keyboards
// and libraries drop it) is accepted as ❤️.
func NormalizeReactionEmoji(e string) (string, bool) {
	e = strings.TrimSpace(e)
	if e == "❤" {
		e = ReactionHeart
	}
	for _, ok := range ReactionEmojis {
		if e == ok {
			return e, true
		}
	}
	return "", false
}

// Reaction mirrors table reactions: a member's one reaction to a check-in
// (BR-R). Changing the emoji updates the row; taking it back deletes it.
type Reaction struct {
	ID        uint `gorm:"primaryKey"`
	CheckInID uint
	UserID    uint
	Emoji     string
	CreatedAt time.Time
	UpdatedAt time.Time
}
