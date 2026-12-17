package requestForm

// SetReactionRequest is the body of PUT /api/clubs/{clubId}/check-ins/{checkInId}/reaction.
type SetReactionRequest struct {
	// Emoji is one of 🔥 👏 💪 ❤️ 🎉 (US-8.1 AC2).
	Emoji string `json:"emoji" example:"🔥" enums:"🔥,👏,💪,❤️,🎉"`
}
