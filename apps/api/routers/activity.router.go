package routers

import (
	"net/http"

	"tiny-habit-club/api/internal/domain/requestForm"
	"tiny-habit-club/api/internal/domain/responseForm"
	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/handler"
	"tiny-habit-club/api/shared/middlewares"
)

// RegisterActivityRoutes mounts /api/clubs/{clubId}/activities (members only).
func RegisterActivityRoutes(r *engine.Engine, h *handler.ActivityHandler, requireAuth middlewares.RequireAuth) {
	g := r.Group("/api/clubs/:clubId/activities", engine.HandlerFunc(requireAuth))
	g.GET("", h.List).Doc(tag("activities"), sum("The club's activity feed, newest first"),
		desc("Active members only; anyone else gets the same 404 as a missing club (US-9.1 AC7). Every member sees "+
			"every item of the club, from before they joined too (AC8, E13). 30 items a page (AC2): pass the "+
			"previous page's nextBefore as before= for older items; the cursor is an item id, so items added "+
			"while scrolling never repeat or skip one. A bad cursor is ACTIVITY_CURSOR_INVALID. Items are "+
			"check-ins for now (backdated ones included, US-6.2 AC3), shown as they are now: latest message, "+
			"editedAt, the actor's current name and picture, and hasLeft for someone no longer in the club "+
			"(US-5.1 AC4). A cancelled check-in's item is gone (US-6.3 AC2). New items arrive on the club's "+
			"stream as checkin.* events with their activityId. Check-in items carry their reactions per emoji with "+
			"who gave them, and myReaction (US-8.1 AC6); a reaction to someone else's check-in is an item of its "+
			"own, type reaction (task 023). US-9.1, PRD 10"),
		body[requestForm.ActivityListQuery](), item[responseForm.ActivityPageResponse](http.StatusOK),
		errOf(http.StatusBadRequest), errOf(http.StatusNotFound))
	g.GET("/:activityId", h.Get).Doc(tag("activities"), sum("One item of the feed"),
		desc("For a client that heard about an item on the club's stream (checkin.created / checkin.updated "+
			"carry activityId): the item as it is now. ACTIVITY_NOT_FOUND if it is not, or no longer, in the "+
			"club (e.g. the check-in was cancelled since). Members only, like the list. US-9.1 AC3"),
		body[requestForm.ActivityItemQuery](), item[responseForm.ActivityResponse](http.StatusOK),
		errOf(http.StatusNotFound))
}
