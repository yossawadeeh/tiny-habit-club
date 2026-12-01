package usecase

import "context"

// HealthStatus is the result of a health check.
type HealthStatus struct {
	Database string // "ok" or "down"
}

// HealthUsecase reports whether the service's dependencies are reachable.
type HealthUsecase interface {
	Check(ctx context.Context) (HealthStatus, error)
}
