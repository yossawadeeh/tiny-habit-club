// Package composeModel holds cross-entity query results (joins, aggregates).
package composeModel

import (
	"time"

	"tiny-habit-club/api/models"
)

// ClubSummary is a club as seen by one active member.
type ClubSummary struct {
	Club        models.Club
	Role        string
	JoinedAt    time.Time // the viewer's latest join (zero when there is no viewer)
	MemberCount int
	Goal        models.ClubGoal  // goal in force today
	PendingGoal *models.ClubGoal // goal that starts with a later period, if any
	Today       time.Time        // the server's date the summary was made for
	MyCheckIn   *models.CheckIn  // the viewer's check-in on Today, if any
}
