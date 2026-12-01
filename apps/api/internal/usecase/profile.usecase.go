package usecase

import (
	"context"

	"tiny-habit-club/api/models"
)

// ProfileUsecase manages display name and profile picture (F2).
type ProfileUsecase interface {
	UpdateDisplayName(ctx context.Context, userID uint, name string) (*models.User, error)
	// SetAvatar validates, resizes and stores a new picture, then deletes the old one.
	SetAvatar(ctx context.Context, userID uint, data []byte) (*models.User, error)
	RemoveAvatar(ctx context.Context, userID uint) (*models.User, error)
	// AvatarURL returns a short-lived URL for the user's picture, or nil.
	AvatarURL(ctx context.Context, u *models.User) (*string, error)
}
