package repository

import (
	"context"

	"gorm.io/gorm"
)

type healthRepository struct{ db *gorm.DB }

// NewHealthRepository returns the Postgres-backed HealthRepository.
func NewHealthRepository(db *gorm.DB) HealthRepository {
	return &healthRepository{db: db}
}

func (r *healthRepository) Ping(ctx context.Context) error {
	sqlDB, err := r.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}
