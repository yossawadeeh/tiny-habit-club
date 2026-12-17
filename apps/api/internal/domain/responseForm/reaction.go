package responseForm

// ReactionMemberResponse is a member who gave a reaction, with their current name.
type ReactionMemberResponse struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	IsMe        bool   `json:"isMe"`
}

// ReactionGroupResponse is one emoji of a check-in: how many gave it and who (US-8.1 AC6).
type ReactionGroupResponse struct {
	Emoji   string                   `json:"emoji" enums:"🔥,👏,💪,❤️,🎉" example:"🔥"`
	Count   int                      `json:"count" example:"2"`
	Members []ReactionMemberResponse `json:"members"`
}

// ReactionSummaryResponse is the reactions to a check-in: only the emoji
// somebody gave, in the order 🔥 👏 💪 ❤️ 🎉, and the caller's own (null = none).
type ReactionSummaryResponse struct {
	Reactions  []ReactionGroupResponse `json:"reactions"`
	MyReaction *string                 `json:"myReaction" enums:"🔥,👏,💪,❤️,🎉"`
}

// ActivityReactionResponse is what an item of type "reaction" is about:
// Actor gave Emoji to the check-in CheckInID of Owner ("X กด 🔥 ให้ Check-in ของ Y").
// Emoji is the reaction as it is now.
type ActivityReactionResponse struct {
	Emoji     string                 `json:"emoji" enums:"🔥,👏,💪,❤️,🎉" example:"🔥"`
	CheckInID string                 `json:"checkInId"`
	Owner     ReactionMemberResponse `json:"owner"`
}
