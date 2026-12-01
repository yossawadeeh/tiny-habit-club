package usecase

import (
	"context"
	"time"

	"tiny-habit-club/api/internal/repository"
	apperror "tiny-habit-club/api/shared/error"
)

type healthUsecase struct{ repo repository.HealthRepository }

// NewHealthUsecase returns the HealthUsecase.
func NewHealthUsecase(repo repository.HealthRepository) HealthUsecase {
	return &healthUsecase{repo: repo}
}

func (u *healthUsecase) Check(ctx context.Context) (HealthStatus, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := u.repo.Ping(ctx); err != nil {
		return HealthStatus{Database: "down"},
			apperror.Unavailable("DB_UNAVAILABLE", "เชื่อมต่อฐานข้อมูลไม่ได้", err)
	}
	return HealthStatus{Database: "ok"}, nil
}
