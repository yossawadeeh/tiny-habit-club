package responseForm

// CheckInResponse is one check-in. date is a calendar day in the server timezone.
type CheckInResponse struct {
	ID          string  `json:"id"`
	Date        string  `json:"date" example:"2026-11-25"`
	Message     *string `json:"message"`
	IsBackdated bool    `json:"isBackdated"`
	// HasPhoto: the photo is at GET /api/clubs/{clubId}/check-ins/{id}/photo.
	HasPhoto bool `json:"hasPhoto"`
	// EditedAt is set once the message was changed ("แก้ไขแล้ว", US-6.1 AC1.4).
	EditedAt  *string `json:"editedAt" example:"2026-11-25T07:05:00+07:00"`
	CreatedAt string  `json:"createdAt" example:"2026-11-25T06:58:00+07:00"`
}

// TodayCheckInResponse is the server's today and my check-in on it, if any,
// plus yesterday for the backdate bar.
type TodayCheckInResponse struct {
	Today     string            `json:"today" example:"2026-11-25"`
	CheckIn   *CheckInResponse  `json:"checkIn"`
	Yesterday YesterdayResponse `json:"yesterday"`
}

// YesterdayResponse: yesterday can be checked in (date = this date) until the end
// of today when canBackdate (BR-C3, US-6.2 AC2), and any check-in on it can be
// cancelled until then (BR-C4).
type YesterdayResponse struct {
	Date        string           `json:"date" example:"2026-11-24"`
	CanBackdate bool             `json:"canBackdate"`
	CheckIn     *CheckInResponse `json:"checkIn"`
}
