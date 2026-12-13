package routers

import (
	"net/http"

	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/handler"
	"tiny-habit-club/api/shared/middlewares"
)

// RegisterMembershipRoutes mounts membership changes under /api/clubs/{clubId} (F5).
func RegisterMembershipRoutes(r *engine.Engine, h *handler.MembershipHandler, requireAuth middlewares.RequireAuth) {
	g := r.Group("/api/clubs/:clubId", engine.HandlerFunc(requireAuth))
	g.POST("/leave", h.Leave).Doc(tag("membership"), sum("Leave a club (members only, not the owner)"),
		desc("Access ends at once: every route of the club, photos included, answers CLUB_NOT_FOUND from the "+
			"next request. Check-ins stay. The owner gets CLUB_OWNER_CANNOT_LEAVE (delete the club instead); "+
			"non-members and leaving twice get CLUB_NOT_FOUND. Joining again with an invite link starts over. "+
			"US-5.1, BR-M4, BR-M6, E13, E20"),
		item[struct{}](http.StatusOK), errOf(http.StatusForbidden), errOf(http.StatusNotFound))
}
