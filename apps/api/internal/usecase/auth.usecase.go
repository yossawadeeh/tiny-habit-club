package usecase

import (
	"context"

	"tiny-habit-club/api/models"
	"tiny-habit-club/api/shared/utils"
)

// RegisterInput is a sign-up request (US-1.1).
type RegisterInput struct {
	Email           string
	Password        string
	PasswordConfirm string
	DisplayName     string
	UserAgent       string
}

// LoginInput is a login request (US-1.2).
type LoginInput struct {
	Email     string
	Password  string
	UserAgent string
}

// ChangePasswordInput is a password change by a signed-in user (US-1.3).
type ChangePasswordInput struct {
	UserID             uint
	SessionID          uint // the session making the change; it stays signed in
	CurrentPassword    string
	NewPassword        string
	NewPasswordConfirm string
}

// AuthResult is a signed-in user plus the tokens to set as cookies.
type AuthResult struct {
	User         *models.User
	AccessToken  string
	RefreshToken string
}

// AuthUsecase handles sign-up, login and request authentication.
type AuthUsecase interface {
	Register(ctx context.Context, in RegisterInput) (*AuthResult, error)
	Login(ctx context.Context, in LoginInput) (*AuthResult, error)
	// Authenticate validates an access token and its session (not revoked,
	// not idle for more than 7 days).
	Authenticate(ctx context.Context, accessToken string) (utils.Principal, error)
	Me(ctx context.Context, userID uint) (*models.User, error)
	// Refresh issues a new access token for a valid refresh token and extends
	// the session's 7-day idle window (US-1.2 AC3).
	Refresh(ctx context.Context, refreshToken string) (*AuthResult, error)
	// Logout revokes the session identified by either token. Idempotent.
	Logout(ctx context.Context, accessToken, refreshToken string) error
	// ChangePassword verifies the current password, sets the new one and signs
	// out every other session of the user (US-1.3).
	ChangePassword(ctx context.Context, in ChangePasswordInput) error
}
