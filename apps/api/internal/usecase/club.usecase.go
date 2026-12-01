package usecase

import (
	"context"

	"tiny-habit-club/api/models/composeModel"
)

// CreateClubInput is a new club (US-3.1).
type CreateClubInput struct {
	Name        string
	Description string
	Emoji       string
	GoalType    string
	GoalTarget  int
}

// UpdateClubInput edits name, description and emoji (US-3.2 AC1).
type UpdateClubInput struct {
	Name        string
	Description string
	Emoji       string
}

// ClubUsecase creates and reads clubs.
type ClubUsecase interface {
	Create(ctx context.Context, userID uint, in CreateClubInput) (*composeModel.ClubSummary, error)
	ListMine(ctx context.Context, userID uint) ([]composeModel.ClubSummary, error)
	// Get returns a club the user is an active member of; otherwise CLUB_NOT_FOUND
	// (non-members can't tell whether the club exists).
	Get(ctx context.Context, userID uint, clubPublicID string) (*composeModel.ClubSummary, error)
	// UpdateInfo applies immediately. Owner only.
	UpdateInfo(ctx context.Context, userID uint, clubPublicID string, in UpdateClubInput) (*composeModel.ClubSummary, error)
	// ChangeGoal sets the goal for the next period of the current goal type
	// (US-3.2 AC2). Owner only.
	ChangeGoal(ctx context.Context, userID uint, clubPublicID, goalType string, target int) (*composeModel.ClubSummary, error)
}
