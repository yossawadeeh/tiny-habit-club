package repository

import (
	"context"
	"time"

	"tiny-habit-club/api/internal/repo"
	"tiny-habit-club/api/models"
)

type rateLimitRepository struct {
	db     *repo.DB
	events *repo.Repository[models.RateLimitEvent]
}

// NewRateLimitRepository returns the Postgres-backed RateLimitRepository.
func NewRateLimitRepository(db *repo.DB) RateLimitRepository {
	return &rateLimitRepository{db: db, events: repo.New[models.RateLimitEvent](db)}
}

func (r *rateLimitRepository) Record(ctx context.Context, userID uint, action string, at time.Time) error {
	return r.events.Create(ctx, &models.RateLimitEvent{UserID: userID, Action: action, CreatedAt: at})
}

func (r *rateLimitRepository) CountSince(ctx context.Context, userID uint, action string, since time.Time) (int64, error) {
	return r.events.Count(ctx, where("user_id = ? AND action = ? AND created_at > ?", userID, action, since))
}

func (r *rateLimitRepository) Consume(ctx context.Context, userID uint, action string, since time.Time, limit int64, at time.Time) (bool, error) {
	return r.ConsumeOnSuccess(ctx, userID, action, since, limit, at, func(context.Context) error { return nil })
}

func (r *rateLimitRepository) ConsumeOnSuccess(ctx context.Context, userID uint, action string, since time.Time, limit int64, at time.Time,
	fn func(ctx context.Context) error) (bool, error) {
	allowed := false
	err := r.db.InTx(ctx, func(ctx context.Context) error {
		// Held until the transaction ends; other users and actions don't wait.
		if err := r.db.Conn(ctx).Exec("SELECT pg_advisory_xact_lock(hashtext(?), ?)", action, int64(userID)%2147483647).Error; err != nil {
			return err
		}
		n, err := r.CountSince(ctx, userID, action, since)
		if err != nil || n >= limit {
			return err
		}
		allowed = true
		if err := fn(ctx); err != nil {
			return err
		}
		return r.Record(ctx, userID, action, at)
	})
	if err != nil {
		return false, err
	}
	return allowed, nil
}
