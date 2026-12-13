package routers

import (
	"net/http"

	"tiny-habit-club/api/internal/domain/requestForm"
	"tiny-habit-club/api/internal/domain/responseForm"
	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/handler"
	"tiny-habit-club/api/shared/middlewares"
)

// RegisterClubRoutes mounts /api/clubs (signed-in only) and /api/invites.
func RegisterClubRoutes(r *engine.Engine, h *handler.ClubHandler, requireAuth middlewares.RequireAuth, optionalAuth middlewares.OptionalAuth) {
	auth := engine.HandlerFunc(requireAuth)

	inv := r.Group("/api/invites")
	inv.GET("/:token", engine.HandlerFunc(optionalAuth), h.PreviewInvite).Doc(tag("invites"),
		sum("Preview a club from an invite link (no login needed)"),
		desc("Emoji, name, goal and member count only. Reset/unknown/deleted links all return INVITE_INVALID. US-4.3 AC1, AC6"),
		item[responseForm.InvitePreviewResponse](http.StatusOK), errOf(http.StatusNotFound))
	inv.POST("/:token/join", auth, h.Join).Doc(tag("invites"), sum("Join a club with an invite link"),
		desc("Joins at once; already a member returns the club. US-4.3"),
		item[responseForm.ClubResponse](http.StatusOK), errOf(http.StatusNotFound), errOf(http.StatusConflict))

	g := r.Group("/api/clubs", auth)
	g.POST("", h.Create).Doc(tag("clubs"), sum("Create a club"),
		desc("Creator becomes owner and first member. Max 20 clubs per user, 10 creations per day. US-3.1"),
		body[requestForm.CreateClubRequest](), item[responseForm.ClubResponse](http.StatusCreated),
		errOf(http.StatusBadRequest), errOf(http.StatusConflict), errOf(http.StatusTooManyRequests))
	g.GET("", h.List).Doc(tag("clubs"), sum("My clubs (Home)"),
		desc("Each club carries myProgress (this period, streak, badge) and checkedInCount today. "+
			"Order: at risk first, then not checked in today, then the rest; within a group in the order the clubs were created. US-3.3 AC1"),
		items[responseForm.ClubResponse](http.StatusOK))
	g.GET("/:clubId", h.Get).Doc(tag("clubs"), sum("One club (members only)"),
		item[responseForm.ClubResponse](http.StatusOK), errOf(http.StatusNotFound))
	g.PATCH("/:clubId", h.Update).Doc(tag("clubs"), sum("Edit name, description and emoji (owner only)"),
		body[requestForm.UpdateClubRequest](), item[responseForm.ClubResponse](http.StatusOK),
		errOf(http.StatusForbidden), errOf(http.StatusNotFound))
	g.PUT("/:clubId/goal", h.ChangeGoal).Doc(tag("clubs"), sum("Change the goal from the next period (owner only)"),
		desc("pendingGoal in the response shows when it starts. Changing back cancels it. US-3.2 AC2"),
		body[requestForm.ChangeGoalRequest](), item[responseForm.ClubResponse](http.StatusOK),
		errOf(http.StatusBadRequest), errOf(http.StatusForbidden))
	g.POST("/:clubId/invite/reset", h.ResetInvite).Doc(tag("invites"), sum("Reset the invite link (owner only)"),
		item[responseForm.ClubResponse](http.StatusOK), errOf(http.StatusForbidden))
}
