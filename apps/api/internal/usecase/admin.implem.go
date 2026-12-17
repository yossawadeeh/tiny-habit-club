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
	users repository.UserRepository
	clock utils.Clock
}

// NewAdminUsecase returns the AdminUsecase.
func NewAdminUsecase(users repository.UserRepository, clock utils.Clock) AdminUsecase {
	return &adminUsecase{users: users, clock: clock}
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
	// Sessions are revoked in the database in the same transaction: every API
	// request checks the session, so the running server rejects them at once (AC3).
	if err := u.users.ResetToTemporary(ctx, user.ID, hash, u.clock.Now()); err != nil {
		return "", apperror.Internal(err)
	}
	return temp, nil
}
