package routers

import (
	"net/http"

	"tiny-habit-club/api/internal/domain/requestForm"
	"tiny-habit-club/api/internal/domain/responseForm"
	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/handler"
	"tiny-habit-club/api/shared/middlewares"
)

// RegisterProgressRoutes mounts /api/clubs/{clubId}/progress (members only).
func RegisterProgressRoutes(r *engine.Engine, h *handler.ProgressHandler, requireAuth middlewares.RequireAuth) {
	g := r.Group("/api/clubs/:clubId", engine.HandlerFunc(requireAuth))
	g.GET("/progress", h.ClubToday).Doc(tag("progress"), sum("Today's card and this period's goal box"),
		desc("Who checked in today (in check-in order, with today's check-in) and who hasn't (by name), "+
			"plus one row per active member: progress in the current period, streak and badge (BR-G4). "+
			"Rows: most check-ins still missing first, then by name ([C #33]). Members who left are not "+
			"counted. A fixed number of queries for up to 30 members. US-7.1"),
		item[responseForm.ClubProgressResponse](http.StatusOK), errOf(http.StatusNotFound))
	// :userId matches the membership routes on /members/:userId (one wildcard name per segment).
	g.GET("/members/:userId/history", h.MemberHistory).Doc(tag("progress"), sum("A member's history calendar for one month"),
		desc("Every day of the month with its state (✅ checked_in, ↩ backdated, ⏳ today, ➖ not_member before the club, "+
			"before joining or between leaving and rejoining, missed, future) and the check-in if any; the goal periods "+
			"overlapping the month, each judged by its own goal (AC3.1); current and longest streak since the latest "+
			"join with its unit (AC1–AC2, E13). Any member can see any current member (AC4); a member who left, or "+
			"someone never in the club, is MEMBER_NOT_FOUND; non-members get CLUB_NOT_FOUND. month is YYYY-MM from "+
			"firstMonth to this month (default: this month), otherwise HISTORY_MONTH_INVALID. A fixed number of queries. US-7.2"),
		body[requestForm.MemberHistoryQuery](), item[responseForm.MemberHistoryResponse](http.StatusOK),
		errOf(http.StatusBadRequest), errOf(http.StatusNotFound))
}
