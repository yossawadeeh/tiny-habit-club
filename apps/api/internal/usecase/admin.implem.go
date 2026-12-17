package usecase

import (
	"context"
	"errors"
	"strings"

	"tiny-habit-club/api/internal/repository"
	apperror "tiny-habit-club/api/shared/error"
	"tiny-habit-club/api/shared/utils"
)

// ErrUserNotFound: no user has the email the admin typed.
var ErrUserNotFound = apperror.NotFound("USER_NOT_FOUND", "ไม่พบผู้ใช้ที่ใช้ Email นี้")

// temporaryPasswordChars is long enough to be hard to guess (≈ 70 bits) and
// within the password rule (8–72 characters, US-1.1 AC3).
const temporaryPasswordChars = 12

type adminUsecase struct {
	users    repository.UserRepository
	sessions repository.SessionRepository
	clock    utils.Clock
}

// NewAdminUsecase returns the AdminUsecase.
func NewAdminUsecase(users repository.UserRepository, sessions repository.SessionRepository, clock utils.Clock) AdminUsecase {
	return &adminUsecase{users: users, sessions: sessions, clock: clock}
}

func (u *adminUsecase) ResetPassword(ctx context.Context, email string) (string, error) {
	user, err := u.users.FindByEmail(ctx, strings.TrimSpace(email))
	if errors.Is(err, repository.ErrNotFound) {
		return "", ErrUserNotFound
	}
	if err != nil {
		return "", apperror.Internal(err)
	}
	temp, err := utils.NewTemporaryPassword(temporaryPasswordChars)
	if err != nil {
		return "", apperror.Internal(err)
	}
	hash, err := utils.HashPassword(temp)
	if err != nil {
		return "", apperror.Internal(err)
	}
	now := u.clock.Now()
	if err := u.users.SetTemporaryPassword(ctx, user.ID, hash, now); err != nil {
		return "", apperror.Internal(err)
	}
	// Revoked in the database: every API request checks the session, so the
	// running server rejects them at once (AC3).
	if _, err := u.sessions.RevokeAllExcept(ctx, user.ID, 0, now); err != nil {
		return "", apperror.Internal(err)
	}
	return temp, nil
}
