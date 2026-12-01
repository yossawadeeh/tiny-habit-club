package repository

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"tiny-habit-club/api/models"
)

type sessionRepository struct{ db *gorm.DB }

// NewSessionRepository returns the Postgres-backed SessionRepository.
func NewSessionRepository(db *gorm.DB) SessionRepository {
	return &sessionRepository{db: db}
}

func (r *sessionRepository) Create(ctx context.Context, s *models.Session) error {
	return mapErr(r.db.WithContext(ctx).Create(s).Error)
}

func (r *sessionRepository) FindByPublicID(ctx context.Context, publicID string) (*models.Session, error) {
	var s models.Session
	if err := r.db.WithContext(ctx).Where("public_id = ?", publicID).First(&s).Error; err != nil {
		return nil, mapErr(err)
	}
	return &s, nil
}

func (r *sessionRepository) FindByRefreshHash(ctx context.Context, hash string) (*models.Session, error) {
	var s models.Session
	if err := r.db.WithContext(ctx).Where("refresh_token_hash = ?", hash).First(&s).Error; err != nil {
		return nil, mapErr(err)
	}
	return &s, nil
}

func (r *sessionRepository) Touch(ctx context.Context, id uint, at time.Time) error {
	return r.db.WithContext(ctx).Model(&models.Session{}).
		Where("id = ? AND revoked_at IS NULL", id).
		Update("last_used_at", at).Error
}

func (r *sessionRepository) RotateRefresh(ctx context.Context, id uint, newHash string, at time.Time) error {
	return mapErr(r.db.WithContext(ctx).Model(&models.Session{}).
		Where("id = ? AND revoked_at IS NULL", id).
		Updates(map[string]any{"refresh_token_hash": newHash, "last_used_at": at}).Error)
}

func (r *sessionRepository) Revoke(ctx context.Context, id uint, at time.Time) error {
	return r.db.WithContext(ctx).Model(&models.Session{}).
		Where("id = ? AND revoked_at IS NULL", id).
		Update("revoked_at", at).Error
}

func (r *sessionRepository) RevokeAllExcept(ctx context.Context, userID, keepID uint, at time.Time) ([]string, error) {
	var revoked []models.Session
	err := r.db.WithContext(ctx).Model(&revoked).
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

type loginAttemptRepository struct{ db *gorm.DB }

// NewLoginAttemptRepository returns the Postgres-backed LoginAttemptRepository.
func NewLoginAttemptRepository(db *gorm.DB) LoginAttemptRepository {
	return &loginAttemptRepository{db: db}
}

func (r *loginAttemptRepository) RecordFailure(ctx context.Context, email string, at time.Time) error {
	return r.db.WithContext(ctx).Create(&models.LoginFailure{Email: email, FailedAt: at}).Error
}

func (r *loginAttemptRepository) CountFailuresSince(ctx context.Context, email string, since time.Time) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&models.LoginFailure{}).
		Where("email = ? AND failed_at > ?", email, since).Count(&n).Error
	return n, err
}

func (r *loginAttemptRepository) ClearFailures(ctx context.Context, email string) error {
	return r.db.WithContext(ctx).Where("email = ?", email).Delete(&models.LoginFailure{}).Error
}

func (r *loginAttemptRepository) LockedUntil(ctx context.Context, email string) (*time.Time, error) {
	var l models.LoginLock
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&l).Error
	if err != nil {
		if mapErr(err) == ErrNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &l.LockedUntil, nil
}

func (r *loginAttemptRepository) SetLock(ctx context.Context, email string, until time.Time) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "email"}},
		DoUpdates: clause.AssignmentColumns([]string{"locked_until"}),
	}).Create(&models.LoginLock{Email: email, LockedUntil: until}).Error
}

func (r *loginAttemptRepository) ClearLock(ctx context.Context, email string) error {
	return r.db.WithContext(ctx).Where("email = ?", email).Delete(&models.LoginLock{}).Error
}
