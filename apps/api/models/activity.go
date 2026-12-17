package models

import "time"

// Activity types of the club feed (US-9.1 AC1). Task 021 writes check-ins;
// task 022 the member and club events; reactions (023) add their own type.
const (
	// ActivityCheckIn: a check-in, backdated ones included. One per check-in;
	// editing its message does not add another (US-6.1 AC1.4) and cancelling
	// it deletes the row (US-6.3 AC2).
	ActivityCheckIn = "checkin"
	// ActivityMemberJoined: ActorID joined the club, or joined again after
	// leaving (E13). Joining a club you are already in adds nothing.
	ActivityMemberJoined = "member_joined"
	// ActivityMemberLeft: ActorID left the club (US-5.1 AC6).
	ActivityMemberLeft = "member_left"
	// ActivityMemberRemoved: the owner removed ActorID, the removed member
	// (US-5.2 AC3).
	ActivityMemberRemoved = "member_removed"
	// ActivityClubUpdated: the owner (ActorID) saved a change to the name,
	// description or emoji, one item per save naming the fields (Data.Fields).
	ActivityClubUpdated = "club_updated"
	// ActivityGoalPending: the owner set a new goal that starts later
	// (Data.GoalType, Target, EffectiveFrom, US-3.2 AC2). Never deleted:
	// changing it again or cancelling it adds an item instead.
	ActivityGoalPending = "goal_pending"
	// ActivityGoalCanceled: the owner changed the goal back to the current one,
	// which cancels the pending goal (Data.GoalType, Target of the goal that stays, [C #37]).
	ActivityGoalCanceled = "goal_canceled"
	// ActivityReaction: ActorID reacted to the check-in CheckInID, which is
	// someone else's (US-9.1 AC1, [C #37]). One per reaction (ReactionID):
	// changing the emoji changes what it shows, taking the reaction back
	// deletes it, and reacting to your own check-in adds none.
	ActivityReaction = "reaction"
)

// Fields of ActivityClubUpdated.Data.Fields, in the order they are listed.
const (
	ClubFieldName        = "name"
	ClubFieldDescription = "description"
	ClubFieldEmoji       = "emoji"
)

// ActivityData is what an item of a club or goal type says, stored as JSON
// in activities.data: a snapshot of the moment, never read from the club as
// it is now.
type ActivityData struct {
	Fields        []string `json:"fields,omitempty"`        // ActivityClubUpdated
	GoalType      string   `json:"goalType,omitempty"`      // goal items
	Target        int      `json:"target,omitempty"`        // goal items
	EffectiveFrom string   `json:"effectiveFrom,omitempty"` // ActivityGoalPending, YYYY-MM-DD
}

// Activity mirrors table activities: one item of a club's permanent feed.
// Rows are written in the same transaction as the change, under the club
// row's lock (ClubEventLog.Record), so a club's ids grow in commit order and
// can be used as the feed's cursor.
type Activity struct {
	ID         uint `gorm:"primaryKey"`
	ClubID     uint
	ActorID    uint // the user who did it
	Type       string
	CheckInID  *uint  // ActivityCheckIn: the check-in; its current data is shown. ActivityReaction: the one reacted to
	ReactionID *uint  // ActivityReaction: the reaction; its current emoji is shown
	Data       []byte `gorm:"type:jsonb"` // ActivityData as JSON, nil for check-ins
	CreatedAt  time.Time
}
