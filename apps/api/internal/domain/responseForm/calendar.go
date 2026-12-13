package responseForm

// ServerTodayResponse is today's date in the server's timezone (BR-T).
type ServerTodayResponse struct {
	Today string `json:"today" example:"2026-11-25"`
}
