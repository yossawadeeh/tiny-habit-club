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

// InvitePreview is what someone with an invite link sees before joining (US-4.3 AC1).
type InvitePreview struct {
	Club     composeModel.ClubSummary // only name, emoji, goal, member count are shown
	IsMember bool                     // the viewer (if signed in) is already a member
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
	// PreviewInvite: userID 0 = not signed in.
	PreviewInvite(ctx context.Context, token string, userID uint) (*InvitePreview, error)
	// Join makes the user a member right away (US-4.3 AC2); joining a club you
	// are already in just returns it (AC4).
	Join(ctx context.Context, userID uint, token string) (*composeModel.ClubSummary, error)
	// ResetInvite issues a new link; the old one stops working (US-4.2). Owner only.
	ResetInvite(ctx context.Context, userID uint, clubPublicID string) (*composeModel.ClubSummary, error)
}
