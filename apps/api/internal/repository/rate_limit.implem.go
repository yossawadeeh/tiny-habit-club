package repository

import (
	"context"
	"time"

	"tiny-habit-club/api/internal/repo"
	"tiny-habit-club/api/models"
)

type rateLimitRepository struct {
	events *repo.Repository[models.RateLimitEvent]
}

// NewRateLimitRepository returns the Postgres-backed RateLimitRepository.
func NewRateLimitRepository(db *repo.DB) RateLimitRepository {
	return &rateLimitRepository{events: repo.New[models.RateLimitEvent](db)}
}

func (r *rateLimitRepository) Record(ctx context.Context, userID uint, action string, at time.Time) error {
	return r.events.Create(ctx, &models.RateLimitEvent{UserID: userID, Action: action, CreatedAt: at})
}

func (r *rateLimitRepository) CountSince(ctx context.Context, userID uint, action string, since time.Time) (int64, error) {
	return r.events.Count(ctx, where("user_id = ? AND action = ? AND created_at > ?", userID, action, since))
}
