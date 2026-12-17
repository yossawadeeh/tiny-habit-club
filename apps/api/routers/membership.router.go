package routers

import (
	"net/http"

	"tiny-habit-club/api/internal/domain/requestForm"
	"tiny-habit-club/api/internal/domain/responseForm"
	"tiny-habit-club/api/internal/engine"
	"tiny-habit-club/api/internal/handler"
	"tiny-habit-club/api/shared/middlewares"
)

// RegisterMembershipRoutes mounts membership under /api/clubs/{clubId} (F5).
func RegisterMembershipRoutes(r *engine.Engine, h *handler.MembershipHandler, requireAuth middlewares.RequireAuth) {
	g := r.Group("/api/clubs/:clubId", engine.HandlerFunc(requireAuth))
	g.DELETE("", h.Delete).Doc(tag("membership"), sum("Delete a club for good (owner only)"),
		desc("name must equal the club name after trimming white space (as JavaScript trim() plus U+0085) "+
			"from both ends, else CLUB_DELETE_NAME_MISMATCH ([C #39]). "+
			"Members, goal history, check-ins and their photos are deleted in one transaction and can't be "+
			"restored; every route of the club and the old invite link (INVITE_INVALID) stop working, and every open "+
			"stream of the club gets club.deleted and ends (US-5.3 AC3). Photos are "+
			"removed from storage in the background after the response; a failure there is only logged (E21). Members get "+
			"CLUB_OWNER_ONLY, others and a second delete get CLUB_NOT_FOUND. US-5.3, PRD 10"),
		body[requestForm.DeleteClubRequest](), item[struct{}](http.StatusOK),
		errOf(http.StatusBadRequest), errOf(http.StatusForbidden), errOf(http.StatusNotFound))
	g.POST("/leave", h.Leave).Doc(tag("membership"), sum("Leave a club (members only, not the owner)"),
		desc("Access ends at once: every route of the club, photos included, answers CLUB_NOT_FOUND from the "+
			"next request, and the member's open streams of the club get access.revoked and end; the others get "+
			"member.left. Check-ins stay. The owner gets CLUB_OWNER_CANNOT_LEAVE (delete the club instead); "+
			"non-members and leaving twice get CLUB_NOT_FOUND. Joining again with an invite link starts over. "+
			"US-5.1, BR-M4, BR-M6, E13, E20"),
		item[struct{}](http.StatusOK), errOf(http.StatusForbidden), errOf(http.StatusNotFound))
	g.GET("/members", h.List).Doc(tag("membership"), sum("Active members (members only)"),
		desc("Owner first, then by latest join. joinedOn is the day of the latest join in the server timezone. "+
			"avatarUrl is a short-lived presigned URL. Non-members get CLUB_NOT_FOUND. US-5.2, PRD 10"),
		items[responseForm.ClubMemberResponse](http.StatusOK), errOf(http.StatusNotFound))
	g.DELETE("/members/:userId", h.Remove).Doc(tag("membership"), sum("Remove a member (owner only)"),
		desc("Same outcome as leaving: access ends at once (open streams get access.revoked and end; the others "+
			"get member.removed) and the member's data stays (US-5.2 AC2, BR-M6). "+
			"resetInvite=true also replaces the invite link in the same transaction (AC4); otherwise the "+
			"removed member can come back with the old link. Members get CLUB_OWNER_ONLY, the owner can't be "+
			"removed (CLUB_CANNOT_REMOVE_OWNER), someone not in the club is MEMBER_NOT_FOUND. Returns the club. PRD 10"),
		body[requestForm.RemoveMemberRequest](), item[responseForm.ClubResponse](http.StatusOK),
		errOf(http.StatusForbidden), errOf(http.StatusNotFound))
}
