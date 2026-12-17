package usecase

import (
	"context"

	"tiny-habit-club/api/models"
	"tiny-habit-club/api/models/composeModel"
)

// ReactionMember is a member who reacted, as they are now.
type ReactionMember struct {
	PublicID    string
	DisplayName string
	IsMe        bool
}

// ReactionGroup is the members who gave one emoji, in the order they reacted.
type ReactionGroup struct {
	Emoji   string
	Members []ReactionMember
}

// ReactionSummary is the reactions to a check-in as one viewer sees them
// (US-8.1 AC6): the groups that have members, in the order of
// models.ReactionEmojis, and the viewer's own emoji ("" = none).
type ReactionSummary struct {
	Groups []ReactionGroup
	Mine   string
}

// ReactionUsecase is F8: reacting to check-ins. Only active members of the
// check-in's club can; anyone else, or a check-in of another club, is a 404
// (CLUB_NOT_FOUND / CHECKIN_NOT_FOUND). Old check-ins, one's own, and those of
// members who left can be reacted to (US-8.1 AC4, AC5).
type ReactionUsecase interface {
	// Set gives the check-in this emoji, replacing the member's earlier one
	// (BR-R). The same emoji again changes nothing. REACTION_EMOJI_INVALID
	// unless it is one of the five.
	Set(ctx context.Context, userID uint, clubPublicID, checkInPublicID, emoji string) (*ReactionSummary, error)
	// Remove takes the member's reaction back; nothing to remove is not an error.
	Remove(ctx context.Context, userID uint, clubPublicID, checkInPublicID string) (*ReactionSummary, error)
}

// SummarizeReactions groups the rows of one check-in for viewer userID.
func SummarizeReactions(rows []composeModel.ReactionRow, userID uint) ReactionSummary {
	var out ReactionSummary
	by := map[string][]ReactionMember{}
	for _, r := range rows {
		by[r.Emoji] = append(by[r.Emoji], ReactionMember{PublicID: r.PublicID, DisplayName: r.DisplayName, IsMe: r.UserID == userID})
		if r.UserID == userID {
			out.Mine = r.Emoji
		}
	}
	for _, e := range models.ReactionEmojis {
		if m := by[e]; len(m) > 0 {
			out.Groups = append(out.Groups, ReactionGroup{Emoji: e, Members: m})
		}
	}
	return out
}
