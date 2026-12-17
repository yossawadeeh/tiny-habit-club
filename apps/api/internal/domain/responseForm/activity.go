package responseForm

// ActivityActorResponse is the member who did an activity, with their current
// name and picture. HasLeft: no longer a member ("ออกจาก Club แล้ว", US-5.1 AC4).
type ActivityActorResponse struct {
	MemberResponse
	HasLeft bool `json:"hasLeft"`
}

// ActivityResponse is one item of the club's activity feed (US-9.1).
type ActivityResponse struct {
	// ID orders the feed (larger = newer) and is the cursor of the next page.
	ID   string `json:"id" example:"123"`
	Type string `json:"type" enums:"checkin" example:"checkin"`
	// CreatedAt is when it happened (for a check-in, when it was made, even if backdated).
	CreatedAt string                `json:"createdAt" example:"2026-11-25T06:58:00+07:00"`
	Actor     ActivityActorResponse `json:"actor"`
	// CheckIn (type checkin) is the check-in as it is now: latest message,
	// editedAt ("แก้ไขแล้ว"), isBackdated ("ย้อนหลัง") and hasPhoto (the
	// thumbnail is GET /api/clubs/{clubId}/check-ins/{id}/photo).
	CheckIn *CheckInResponse `json:"checkIn"`
}

// ActivityPageResponse is one page of the feed, newest first (US-9.1 AC2).
type ActivityPageResponse struct {
	Items []ActivityResponse `json:"items"`
	// NextBefore is the before= of the next (older) page; null when there is none.
	NextBefore *string `json:"nextBefore" example:"94"`
}
