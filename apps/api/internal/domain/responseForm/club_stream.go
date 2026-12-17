package responseForm

// ClubStreamEventData documents the JSON in an event's data line. The stream
// itself is text/event-stream: "id: <seq>", "event: <type>", "data: <json>".
// Types: checkin.created, checkin.updated, checkin.deleted (checkInId,
// memberId, date); member.left, member.removed (memberId); ready (the stream
// is live, data {}); reset (reload everything, data {}); and the two that end
// the stream: access.revoked (reason) and club.deleted (data {}).
// Lines starting with ":" are heartbeats.
type ClubStreamEventData struct {
	CheckInID string `json:"checkInId,omitempty" description:"checkin.* only"`
	MemberID  string `json:"memberId,omitempty" description:"checkin.*: the member who made the change; member.*: the member who left or was removed"`
	Date      string `json:"date,omitempty" example:"2026-11-25" description:"checkin.* only"`
	Reason    string `json:"reason,omitempty" enum:"left,removed" description:"access.revoked only: you left (maybe in another tab) or the owner removed you"`
}
