package requestForm

// MemberHistoryQuery is the request of GET /api/clubs/{clubId}/members/{userId}/history.
type MemberHistoryQuery struct {
	ClubID string `path:"clubId" required:"true"`
	// UserID is the member's public user id (members[].member.id in /progress).
	UserID string `path:"userId" required:"true"`
	// Month is YYYY-MM between firstMonth and this month. Empty = this month.
	Month string `query:"month" example:"2026-11"`
}
