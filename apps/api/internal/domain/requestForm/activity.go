package requestForm

// ActivityListQuery is the request of GET /api/clubs/{clubId}/activities.
type ActivityListQuery struct {
	ClubID string `path:"clubId" required:"true"`
	// Before is the previous page's nextBefore: items older than it. Empty = the newest page.
	Before string `query:"before" example:"123"`
}

// ActivityItemQuery is the request of GET /api/clubs/{clubId}/activities/{activityId}.
type ActivityItemQuery struct {
	ClubID     string `path:"clubId" required:"true"`
	ActivityID string `path:"activityId" required:"true" example:"123"`
}
