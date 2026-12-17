package responseForm

// ClubStreamEventData documents the JSON in an event's data line. The stream
// itself is text/event-stream: "id: <seq>", "event: <type>", "data: <json>".
// Types: checkin.created, checkin.updated, checkin.deleted (data below);
// ready (the stream is live, data {}); reset (reload everything, data {}).
// Lines starting with ":" are heartbeats.
type ClubStreamEventData struct {
	CheckInID string `json:"checkInId"`
	MemberID  string `json:"memberId" description:"The member who made the change"`
	Date      string `json:"date" example:"2026-11-25"`
}
