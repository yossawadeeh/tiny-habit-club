package usecase

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/shared/constants"
	apperror "tiny-habit-club/api/shared/error"
	"tiny-habit-club/api/shared/events"
	"tiny-habit-club/api/shared/utils"
)

// Error codes and user-facing messages (Thai, per PRD).
var (
	ErrEmailInvalid         = apperror.BadRequest("EMAIL_INVALID", "รูปแบบ Email ไม่ถูกต้อง")
	ErrEmailTaken           = apperror.Conflict("EMAIL_TAKEN", "Email นี้ถูกใช้แล้ว")
	ErrPasswordLength       = apperror.BadRequest("PASSWORD_LENGTH", "Password ต้องยาว 8–72 ตัวอักษร")
	ErrPasswordMismatch     = apperror.BadRequest("PASSWORD_MISMATCH", "Password ทั้งสองช่องไม่ตรงกัน")
	ErrDisplayNameLength    = apperror.BadRequest("DISPLAY_NAME_LENGTH", "ชื่อที่แสดงต้องยาว 1–30 ตัวอักษร")
	ErrInvalidCredentials   = apperror.Unauthorized("INVALID_CREDENTIALS", "Email หรือ Password ไม่ถูกต้อง")
	ErrUnauthenticated      = apperror.Unauthorized("UNAUTHENTICATED", "กรุณาเข้าสู่ระบบ")
	ErrCurrentPasswordWrong = apperror.BadRequest("CURRENT_PASSWORD_WRONG", "รหัสผ่านปัจจุบันไม่ถูกต้อง")
	// ErrSameAsTemporary: the new password must not be the admin's temporary
	// one, or the reset would leave a password someone else has seen (US-12.1).
	ErrSameAsTemporary = apperror.BadRequest("PASSWORD_SAME_AS_TEMPORARY", "รหัสผ่านใหม่ต้องไม่ซ้ำกับรหัสผ่านชั่วคราว")
)

// loginLockedError tells the user how long to wait (US-1.2 AC2).
func loginLockedError(remaining time.Duration) error {
	minutes := int(math.Ceil(remaining.Minutes()))
	if minutes < 1 {
		minutes = 1
	}
	return apperror.TooManyRequests("LOGIN_LOCKED", fmt.Sprintf("ลองใหม่ได้ในอีก %d นาที", minutes))
}

// sessionTouchInterval limits last_used_at writes to one per minute per session.
const sessionTouchInterval = time.Minute

type authUsecase struct {
	users    repository.UserRepository
	sessions repository.SessionRepository
	attempts repository.LoginAttemptRepository
	clock    utils.Clock
	revoked  *events.SessionRevocations
	tokens   TokenIssuer
	// dummyHash is verified against when the email doesn't exist, so a wrong
	// email takes as long as a wrong password (no account enumeration by timing).
	dummyHash string
}

// NewAuthUsecase returns the AuthUsecase.
func NewAuthUsecase(
	cfg *config.Config,
	users repository.UserRepository,
	sessions repository.SessionRepository,
	attempts repository.LoginAttemptRepository,
	clock utils.Clock,
	revoked *events.SessionRevocations,
	tokens TokenIssuer,
) (AuthUsecase, error) {
	dummy, err := utils.HashPassword("dummy-password-for-timing")
	if err != nil {
		return nil, err
	}
	return &authUsecase{users: users, sessions: sessions, attempts: attempts, clock: clock, revoked: revoked, tokens: tokens, dummyHash: dummy}, nil
}

// ValidatePassword enforces US-1.1 AC3 length (counted in characters).
func ValidatePassword(password string) error {
	n := utils.RuneCount(password)
	if n < constants.PasswordMinChars || n > constants.PasswordMaxChars {
		return ErrPasswordLength
	}
	return nil
}

// NormalizeDisplayName trims and validates F2 AC1 (1–30 characters, emoji allowed).
func NormalizeDisplayName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if n := utils.CharCount(name); n < 1 || n > constants.DisplayNameMaxChars {
		return "", ErrDisplayNameLength
	}
	return name, nil
}

func (u *authUsecase) Register(ctx context.Context, in RegisterInput) (*AuthResult, error) {
	email := utils.NormalizeEmail(in.Email)
	if !utils.IsValidEmail(email) {
		return nil, ErrEmailInvalid
	}
	name, err := NormalizeDisplayName(in.DisplayName)
	if err != nil {
		return nil, err
	}
	if err := ValidatePassword(in.Password); err != nil {
		return nil, err
	}
	if in.Password != in.PasswordConfirm {
		return nil, ErrPasswordMismatch
	}
	hash, err := utils.HashPassword(in.Password)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	now := u.clock.Now()
	user := &models.User{
		PublicID:          utils.NewPublicID(),
		Email:             email,
		PasswordHash:      hash,
		DisplayName:       name,
		PasswordChangedAt: now,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	if err := u.users.Create(ctx, user); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return nil, ErrEmailTaken
		}
		return nil, apperror.Internal(err)
	}
	// US-1.1 AC5: no email verification, sign the user in right away.
	return u.startSession(ctx, user, in.UserAgent)
}

func (u *authUsecase) Login(ctx context.Context, in LoginInput) (*AuthResult, error) {
	email := utils.NormalizeEmail(in.Email)
	now := u.clock.Now()

	until, err := u.attempts.LockedUntil(ctx, email)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if until != nil && now.Before(*until) {
		return nil, loginLockedError(until.Sub(now))
	}

	user, err := u.users.FindByEmail(ctx, email)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, apperror.Internal(err)
	}
	hash := u.dummyHash
	if user != nil {
		hash = user.PasswordHash
	}
	ok, verr := utils.VerifyPassword(in.Password, hash)
	if verr != nil {
		return nil, apperror.Internal(verr)
	}
	if user == nil || !ok {
		return nil, u.recordFailure(ctx, email, now)
	}

	if err := u.attempts.ClearFailures(ctx, email); err != nil {
		return nil, apperror.Internal(err)
	}
	if until != nil {
		if err := u.attempts.ClearLock(ctx, email); err != nil {
			return nil, apperror.Internal(err)
		}
	}
	return u.startSession(ctx, user, in.UserAgent)
}

// recordFailure counts a failed login; the 5th failure within 15 minutes locks
// the email for 15 minutes from now.
func (u *authUsecase) recordFailure(ctx context.Context, email string, now time.Time) error {
	if err := u.attempts.RecordFailure(ctx, email, now); err != nil {
		return apperror.Internal(err)
	}
	n, err := u.attempts.CountFailuresSince(ctx, email, now.Add(-constants.LoginFailureWindow))
	if err != nil {
		return apperror.Internal(err)
	}
	if n >= constants.LoginMaxFailures {
		if err := u.attempts.SetLock(ctx, email, now.Add(constants.LoginLockDuration)); err != nil {
			return apperror.Internal(err)
		}
		if err := u.attempts.ClearFailures(ctx, email); err != nil {
			return apperror.Internal(err)
		}
		return loginLockedError(constants.LoginLockDuration)
	}
	return ErrInvalidCredentials
}

func (u *authUsecase) startSession(ctx context.Context, user *models.User, userAgent string) (*AuthResult, error) {
	refresh, err := utils.NewRandomToken(32)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	now := u.clock.Now()
	s := &models.Session{
		PublicID:         utils.NewPublicID(),
		UserID:           user.ID,
		RefreshTokenHash: utils.HashToken(refresh),
		UserAgent:        truncate(userAgent, 500),
		CreatedAt:        now,
		LastUsedAt:       now,
	}
	if err := u.sessions.Create(ctx, s); err != nil {
		return nil, apperror.Internal(err)
	}
	access, err := u.tokens.IssueAccess(s.PublicID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return &AuthResult{User: user, AccessToken: access, RefreshToken: refresh}, nil
}

func (u *authUsecase) Authenticate(ctx context.Context, accessToken string) (utils.Principal, error) {
	if accessToken == "" {
		return utils.Principal{}, ErrUnauthenticated
	}
	now := u.clock.Now()
	sessionID, err := u.tokens.ParseAccess(accessToken)
	if err != nil {
		return utils.Principal{}, ErrUnauthenticated
	}
	s, err := u.sessions.FindByPublicID(ctx, sessionID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return utils.Principal{}, ErrUnauthenticated
		}
		return utils.Principal{}, apperror.Internal(err)
	}
	if !sessionActive(s, now) {
		return utils.Principal{}, ErrUnauthenticated
	}
	user, err := u.users.FindByID(ctx, s.UserID)
	if err != nil {
		return utils.Principal{}, ErrUnauthenticated
	}
	if now.Sub(s.LastUsedAt) >= sessionTouchInterval {
		if err := u.sessions.Touch(ctx, s.ID, now); err != nil {
			return utils.Principal{}, apperror.Internal(err)
		}
	}
	return utils.Principal{UserID: user.ID, UserPublicID: user.PublicID, SessionID: s.ID, SessionPublicID: s.PublicID,
		MustChangePassword: user.MustChangePassword}, nil
}

func (u *authUsecase) Me(ctx context.Context, userID uint) (*models.User, error) {
	user, err := u.users.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrUnauthenticated
		}
		return nil, apperror.Internal(err)
	}
	return user, nil
}

// sessionActive: not revoked and used within the last 7 days (US-1.2 AC3).
func sessionActive(s *models.Session, now time.Time) bool {
	return s.RevokedAt == nil && now.Sub(s.LastUsedAt) <= constants.SessionIdleTTL
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}

// Refresh does not rotate the refresh token: with rotation, two tabs
// refreshing at the same moment would sign each other out. The token is
// httpOnly and only sent to /api/auth, which limits theft for the MVP.
func (u *authUsecase) Refresh(ctx context.Context, refreshToken string) (*AuthResult, error) {
	if refreshToken == "" {
		return nil, ErrUnauthenticated
	}
	now := u.clock.Now()
	s, err := u.sessions.FindByRefreshHash(ctx, utils.HashToken(refreshToken))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrUnauthenticated
		}
		return nil, apperror.Internal(err)
	}
	if !sessionActive(s, now) {
		return nil, ErrUnauthenticated
	}
	user, err := u.users.FindByID(ctx, s.UserID)
	if err != nil {
		return nil, ErrUnauthenticated
	}
	if err := u.sessions.Touch(ctx, s.ID, now); err != nil {
		return nil, apperror.Internal(err)
	}
	access, err := u.tokens.IssueAccess(s.PublicID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return &AuthResult{User: user, AccessToken: access, RefreshToken: refreshToken}, nil
}

func (u *authUsecase) Logout(ctx context.Context, accessToken, refreshToken string) error {
	s, err := u.sessionFromTokens(ctx, accessToken, refreshToken)
	if err != nil || s == nil || s.RevokedAt != nil {
		return err // nothing to revoke: logout stays idempotent
	}
	if err := u.sessions.Revoke(ctx, s.ID, u.clock.Now()); err != nil {
		return apperror.Internal(err)
	}
	userPublicID := ""
	if user, err := u.users.FindByID(ctx, s.UserID); err == nil {
		userPublicID = user.PublicID
	}
	u.revoked.Publish(events.SessionsRevoked{UserPublicID: userPublicID, SessionPublicIDs: []string{s.PublicID}})
	return nil
}

// sessionFromTokens finds the session from a valid access token, or else from
// the refresh token (its cookie is sent to /api/auth/logout, so logout works
// after the access token expired).
func (u *authUsecase) sessionFromTokens(ctx context.Context, accessToken, refreshToken string) (*models.Session, error) {
	if accessToken != "" {
		if sessionID, err := u.tokens.ParseAccess(accessToken); err == nil {
			s, err := u.sessions.FindByPublicID(ctx, sessionID)
			if err == nil {
				return s, nil
			}
			if !errors.Is(err, repository.ErrNotFound) {
				return nil, apperror.Internal(err)
			}
		}
	}
	if refreshToken != "" {
		s, err := u.sessions.FindByRefreshHash(ctx, utils.HashToken(refreshToken))
		if err == nil {
			return s, nil
		}
		if !errors.Is(err, repository.ErrNotFound) {
			return nil, apperror.Internal(err)
		}
	}
	return nil, nil
}

func (u *authUsecase) ChangePassword(ctx context.Context, in ChangePasswordInput) error {
	user, err := u.users.FindByID(ctx, in.UserID)
	if err != nil {
		return ErrUnauthenticated
	}
	ok, err := utils.VerifyPassword(in.CurrentPassword, user.PasswordHash)
	if err != nil {
		return apperror.Internal(err)
	}
	if !ok {
		return ErrCurrentPasswordWrong
	}
	if err := ValidatePassword(in.NewPassword); err != nil {
		return err
	}
	if in.NewPassword != in.NewPasswordConfirm {
		return ErrPasswordMismatch
	}
	if user.MustChangePassword && in.NewPassword == in.CurrentPassword {
		return ErrSameAsTemporary
	}
	hash, err := utils.HashPassword(in.NewPassword)
	if err != nil {
		return apperror.Internal(err)
	}
	now := u.clock.Now()
	if err := u.users.UpdatePassword(ctx, user.ID, hash, now); err != nil {
		return apperror.Internal(err)
	}
	revoked, err := u.sessions.RevokeAllExcept(ctx, user.ID, in.SessionID, now)
	if err != nil {
		return apperror.Internal(err)
	}
	u.revoked.Publish(events.SessionsRevoked{UserPublicID: user.PublicID, SessionPublicIDs: revoked})
	return nil
}
