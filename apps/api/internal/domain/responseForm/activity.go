package responseForm

// ActivityActorResponse is the member who did an activity, with their current
// name and picture. HasLeft: no longer a member ("ออกจาก Club แล้ว", US-5.1 AC4).
type ActivityActorResponse struct {
	MemberResponse
	HasLeft bool `json:"hasLeft"`
}

// ActivityGoalResponse is the goal a goal item is about, as it was when the
// item was written. EffectiveFrom (goal_pending only, YYYY-MM-DD in the
// server timezone) is when the goal starts.
type ActivityGoalResponse struct {
	Type          string  `json:"type" enums:"daily,weekly,monthly" example:"daily"`
	Target        int     `json:"target" example:"1"`
	EffectiveFrom *string `json:"effectiveFrom" example:"2026-11-29"`
}

// ActivityResponse is one item of the club's activity feed (US-9.1).
type ActivityResponse struct {
	// ID orders the feed (larger = newer) and is the cursor of the next page.
	ID string `json:"id" example:"123"`
	// Type: checkin; member_joined, member_left (Actor left) and
	// member_removed (Actor was removed by the owner); club_updated (the
	// owner, Actor, changed ChangedFields); goal_pending (a goal that starts
	// later was set) and goal_canceled (the owner changed back to the
	// current goal, so the pending one is off) — both carry Goal; reaction
	// (Actor gave Reaction.emoji to Reaction.owner's check-in).
	Type string `json:"type" enums:"checkin,member_joined,member_left,member_removed,club_updated,goal_pending,goal_canceled,reaction" example:"checkin"`
	// CreatedAt is when it happened (for a check-in, when it was made, even if backdated).
	CreatedAt string                `json:"createdAt" example:"2026-11-25T06:58:00+07:00"`
	Actor     ActivityActorResponse `json:"actor"`
	// CheckIn (type checkin) is the check-in as it is now: latest message,
	// editedAt ("แก้ไขแล้ว"), isBackdated ("ย้อนหลัง") and hasPhoto (the
	// thumbnail is GET /api/clubs/{clubId}/check-ins/{id}/photo).
	CheckIn *CheckInResponse `json:"checkIn"`
	// ChangedFields (club_updated): what the save changed, in the order
	// name, description, emoji. Empty for other types.
	ChangedFields []string `json:"changedFields" enums:"name,description,emoji"`
	// Goal (goal_pending, goal_canceled): for goal_pending the new goal and when
	// it starts; for goal_canceled the goal that stays. Null for other types.
	Goal *ActivityGoalResponse `json:"goal"`
	// Reactions (checkin): the check-in's reactions per emoji with who gave
	// them, and MyReaction the caller's own (null = none) (US-8.1 AC6). Empty
	// for other types.
	Reactions  []ReactionGroupResponse `json:"reactions"`
	MyReaction *string                 `json:"myReaction"`
	// Reaction (reaction): which emoji, on whose check-in. Null for other types.
	Reaction *ActivityReactionResponse `json:"reaction"`
}

// ActivityPageResponse is one page of the feed, newest first (US-9.1 AC2).
type ActivityPageResponse struct {
	Items []ActivityResponse `json:"items"`
	// NextBefore is the before= of the next (older) page; null when there is none.
	NextBefore *string `json:"nextBefore" example:"94"`
}
