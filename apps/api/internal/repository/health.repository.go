package repository

import "context"

// HealthRepository checks the data store.
type HealthRepository interface {
	Ping(ctx context.Context) error
}
