package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"tiny-habit-club/api/models"
)

type rateLimitRepository struct{ db *gorm.DB }

// NewRateLimitRepository returns the Postgres-backed RateLimitRepository.
func NewRateLimitRepository(db *gorm.DB) RateLimitRepository {
	return &rateLimitRepository{db: db}
}

func (r *rateLimitRepository) Record(ctx context.Context, userID uint, action string, at time.Time) error {
	return r.db.WithContext(ctx).Create(&models.RateLimitEvent{UserID: userID, Action: action, CreatedAt: at}).Error
}

func (r *rateLimitRepository) CountSince(ctx context.Context, userID uint, action string, since time.Time) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&models.RateLimitEvent{}).
		Where("user_id = ? AND action = ? AND created_at > ?", userID, action, since).Count(&n).Error
	return n, err
}
