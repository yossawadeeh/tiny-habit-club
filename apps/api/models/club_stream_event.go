package models

import "time"

// Club stream event types (task 020). Payloads carry IDs only: the client
// refetches the data from the API (real-time is a notification channel).
const (
	StreamCheckInCreated = "checkin.created"
	StreamCheckInUpdated = "checkin.updated"
	StreamCheckInDeleted = "checkin.deleted"
	// A member left or was removed: the rest refetch the today card and the
	// goal box (US-5.1 AC5). data {memberId}. Logged like the check-ins.
	StreamMemberLeft    = "member.left"
	StreamMemberRemoved = "member.removed"
	// A member joined or joined again: the rest refetch the today card and the
	// member count (task 022). data {memberId, activityId}.
	StreamMemberJoined = "member.joined"
	// The owner changed the name, description or emoji, or set or cancelled
	// the pending goal: the rest refetch the club (task 022). data {memberId, activityId}.
	StreamClubUpdated = "club.updated"
	// A member set or changed a reaction on a check-in, or took it back
	// (task 023, RT-S2). data {checkInId, memberId (who reacted), activityId
	// (the reaction's feed item, not for a reaction to one's own check-in),
	// checkInActivityId (the check-in's feed item, whose reactions changed)}.
	StreamReactionSet     = "reaction.set"
	StreamReactionDeleted = "reaction.deleted"
)

// Events that end a stream (task 049). They are not logged: they go only to
// the streams that lose access, through the hub, and the stream ends after.
const (
	// StreamAccessRevoked: you left or were removed. data {reason: left|removed}.
	StreamAccessRevoked = "access.revoked"
	// StreamClubDeleted: the club was deleted. data {}.
	StreamClubDeleted = "club.deleted"
)

// ClubStreamEvent mirrors table club_stream_events: one event of a club's
// real-time stream, kept for 24 hours so a client that reconnects can get
// what it missed (RT-S3, RT-S4).
type ClubStreamEvent struct {
	ID        uint `gorm:"primaryKey"`
	ClubID    uint
	Seq       int64
	Type      string
	Payload   []byte `gorm:"type:jsonb"`
	CreatedAt time.Time
}
