package routers

import (
	"net/http"

	"tiny-habit-club/api/internal/domain/requestForm"
	"tiny-habit-club/api/internal/domain/responseForm"
	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/handler"
	"tiny-habit-club/api/shared/middlewares"
)

// RegisterReactionRoutes mounts /api/clubs/{clubId}/check-ins/{checkInId}/reaction (members only).
func RegisterReactionRoutes(r *engine.Engine, h *handler.ReactionHandler, requireAuth middlewares.RequireAuth) {
	g := r.Group("/api/clubs/:clubId/check-ins/:checkInId/reaction", engine.HandlerFunc(requireAuth))
	g.PUT("", h.Set).Doc(tag("reactions"), sum("Set or change my reaction to a check-in"),
		desc("emoji is one of 🔥 👏 💪 ❤️ 🎉 (REACTION_EMOJI_INVALID otherwise). One reaction per member per "+
			"check-in (BR-R): a different emoji replaces mine, the same one changes nothing, and two requests "+
			"at once still leave one. Any check-in of the club works: mine, an old one, one of a member who "+
			"left (US-8.1 AC4, AC5). Active members only; someone outside the club, or a check-in of another "+
			"club, gets 404 (CLUB_NOT_FOUND / CHECKIN_NOT_FOUND). The first reaction to someone else's "+
			"check-in adds one feed item, changing the emoji edits it, none for my own check-in (US-9.1 AC1). "+
			"Tells the club's stream reaction.set. Returns the check-in's reactions. US-8.1, BR-R"),
		body[requestForm.SetReactionRequest](), item[responseForm.ReactionSummaryResponse](http.StatusOK),
		errOf(http.StatusBadRequest), errOf(http.StatusNotFound))
	g.DELETE("", h.Remove).Doc(tag("reactions"), sum("Take my reaction back"),
		desc("Deletes my reaction and its feed item, leaving no trace of it (US-9.1 AC1). Nothing to take "+
			"back is not an error. Tells the club's stream reaction.deleted. Returns the check-in's reactions. "+
			"Same access rules as PUT. US-8.1 AC3"),
		item[responseForm.ReactionSummaryResponse](http.StatusOK), errOf(http.StatusNotFound))
}
