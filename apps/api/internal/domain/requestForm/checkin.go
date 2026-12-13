package requestForm

// CreateCheckInRequest is the body of POST /api/clubs/{clubId}/check-ins.
type CreateCheckInRequest struct {
	// Date is the server's "today" when the check-in sheet opened (GET
	// /check-ins/today), so a slow request after midnight keeps the day the
	// member started (E19). Empty = today.
	Date    string `json:"date" example:"2026-11-25"`
	Message string `json:"message" example:"5 กม. เหนื่อยมาก 😂"`
}

// EditCheckInRequest is the body of PATCH /api/clubs/{clubId}/check-ins/{checkInId}.
type EditCheckInRequest struct {
	// Message replaces the old one; "" removes it.
	Message string `json:"message" example:"5 กม. ลมเย็นมาก"`
}
