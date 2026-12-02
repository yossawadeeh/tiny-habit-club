package repository

import (
	"context"

	"tiny-habit-club/api/internal/repo"
)

type healthRepository struct{ db *repo.DB }

// NewHealthRepository returns the Postgres-backed HealthRepository.
func NewHealthRepository(db *repo.DB) HealthRepository {
	return &healthRepository{db: db}
}

func (r *healthRepository) Ping(ctx context.Context) error {
	return r.db.Ping(ctx)
}
