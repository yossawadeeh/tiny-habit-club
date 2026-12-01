// Package composeModel holds cross-entity query results (joins, aggregates).
package composeModel

import "tiny-habit-club/api/models"

// ClubSummary is a club as seen by one active member.
type ClubSummary struct {
	Club        models.Club
	Role        string
	MemberCount int
	Goal        models.ClubGoal  // goal in force today
	PendingGoal *models.ClubGoal // goal that starts with a later period, if any
}
