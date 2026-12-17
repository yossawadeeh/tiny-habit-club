package responseForm

// ClubStreamEventData documents the JSON in an event's data line. The stream
// itself is text/event-stream: "id: <seq>", "event: <type>", "data: <json>".
// Types: checkin.created, checkin.updated, checkin.deleted (checkInId,
// memberId, date, activityId); reaction.set, reaction.deleted (checkInId,
// memberId = who reacted, activityId, checkInActivityId); member.left, member.removed (memberId); ready (the stream
// is live, data {}); reset (reload everything, data {}); and the two that end
// the stream: access.revoked (reason) and club.deleted (data {}).
// Lines starting with ":" are heartbeats.
type ClubStreamEventData struct {
	CheckInID string `json:"checkInId,omitempty" description:"checkin.* only"`
	MemberID  string `json:"memberId,omitempty" description:"checkin.*: the member who made the change; member.*: the member who left or was removed"`
	Date      string `json:"date,omitempty" example:"2026-11-25" description:"checkin.* only"`
	// ActivityID is the check-in's item in GET /api/clubs/{clubId}/activities (task 021).
	ActivityID string `json:"activityId,omitempty" example:"123" description:"checkin.* and reaction.*: the check-in's (checkin.*) or the reaction's (reaction.*, none for your own check-in) feed item; fetch it from /activities/{activityId} (created, updated) or drop it (deleted)"`
	// CheckInActivityID is the reacted check-in's feed item, whose reactions changed (task 023).
	CheckInActivityID string `json:"checkInActivityId,omitempty" example:"120" description:"reaction.* only: refetch this item from /activities/{id}; it is the check-in's own item, not the reaction's"`
	Reason            string `json:"reason,omitempty" enum:"left,removed" description:"access.revoked only: you left (maybe in another tab) or the owner removed you"`
}
