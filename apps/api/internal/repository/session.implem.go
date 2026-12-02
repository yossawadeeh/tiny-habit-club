package repository

import (
	"context"
	"time"

	"gorm.io/gorm/clause"

	"tiny-habit-club/api/internal/repo"
	"tiny-habit-club/api/models"
)

type sessionRepository struct {
	sessions *repo.Repository[models.Session]
}

// NewSessionRepository returns the Postgres-backed SessionRepository.
func NewSessionRepository(db *repo.DB) SessionRepository {
	return &sessionRepository{sessions: repo.New[models.Session](db)}
}

func (r *sessionRepository) Create(ctx context.Context, s *models.Session) error {
	return mapErr(r.sessions.Create(ctx, s))
}

func (r *sessionRepository) FindByPublicID(ctx context.Context, publicID string) (*models.Session, error) {
	s, err := r.sessions.First(ctx, where("public_id = ?", publicID))
	return s, mapErr(err)
}

func (r *sessionRepository) FindByRefreshHash(ctx context.Context, hash string) (*models.Session, error) {
	s, err := r.sessions.First(ctx, where("refresh_token_hash = ?", hash))
	return s, mapErr(err)
}

func (r *sessionRepository) Touch(ctx context.Context, id uint, at time.Time) error {
	return r.sessions.Query(ctx).Where("id = ? AND revoked_at IS NULL", id).Update("last_used_at", at).Error
}

func (r *sessionRepository) Revoke(ctx context.Context, id uint, at time.Time) error {
	return r.sessions.Query(ctx).Where("id = ? AND revoked_at IS NULL", id).Update("revoked_at", at).Error
}

func (r *sessionRepository) RevokeAllExcept(ctx context.Context, userID, keepID uint, at time.Time) ([]string, error) {
	var revoked []models.Session
	err := r.sessions.DB().Conn(ctx).Model(&revoked).
		Clauses(clause.Returning{Columns: []clause.Column{{Name: "public_id"}}}).
		Where("user_id = ? AND id <> ? AND revoked_at IS NULL", userID, keepID).
		Update("revoked_at", at).Error
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(revoked))
	for _, s := range revoked {
		ids = append(ids, s.PublicID)
	}
	return ids, nil
}

type loginAttemptRepository struct {
	failures *repo.Repository[models.LoginFailure]
	locks    *repo.Repository[models.LoginLock]
}

// NewLoginAttemptRepository returns the Postgres-backed LoginAttemptRepository.
func NewLoginAttemptRepository(db *repo.DB) LoginAttemptRepository {
	return &loginAttemptRepository{failures: repo.New[models.LoginFailure](db), locks: repo.New[models.LoginLock](db)}
}

func (r *loginAttemptRepository) RecordFailure(ctx context.Context, email string, at time.Time) error {
	return r.failures.Create(ctx, &models.LoginFailure{Email: email, FailedAt: at})
}

func (r *loginAttemptRepository) CountFailuresSince(ctx context.Context, email string, since time.Time) (int64, error) {
	return r.failures.Count(ctx, where("email = ? AND failed_at > ?", email, since))
}

func (r *loginAttemptRepository) ClearFailures(ctx context.Context, email string) error {
	return r.failures.Query(ctx).Where("email = ?", email).Delete(&models.LoginFailure{}).Error
}

func (r *loginAttemptRepository) LockedUntil(ctx context.Context, email string) (*time.Time, error) {
	l, err := r.locks.First(ctx, where("email = ?", email))
	if err != nil {
		if mapErr(err) == ErrNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &l.LockedUntil, nil
}

func (r *loginAttemptRepository) SetLock(ctx context.Context, email string, until time.Time) error {
	return r.locks.DB().Conn(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "email"}},
		DoUpdates: clause.AssignmentColumns([]string{"locked_until"}),
	}).Create(&models.LoginLock{Email: email, LockedUntil: until}).Error
}

func (r *loginAttemptRepository) ClearLock(ctx context.Context, email string) error {
	return r.locks.Query(ctx).Where("email = ?", email).Delete(&models.LoginLock{}).Error
}
