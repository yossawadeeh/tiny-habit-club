package requestForm

// ChatHistoryQuery is the request of GET /api/clubs/{clubId}/messages.
type ChatHistoryQuery struct {
	ClubID string `path:"clubId" required:"true"`
	// Before is the previous page's nextBefore: messages older than it. Empty = the latest page.
	Before string `query:"before" example:"51"`
}
