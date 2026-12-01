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

// ClubUsecase creates and reads clubs.
type ClubUsecase interface {
	Create(ctx context.Context, userID uint, in CreateClubInput) (*composeModel.ClubSummary, error)
	ListMine(ctx context.Context, userID uint) ([]composeModel.ClubSummary, error)
	// Get returns a club the user is an active member of; otherwise CLUB_NOT_FOUND
	// (non-members can't tell whether the club exists).
	Get(ctx context.Context, userID uint, clubPublicID string) (*composeModel.ClubSummary, error)
}
