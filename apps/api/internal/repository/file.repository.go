package repository

import (
	"context"
	"time"

	"tiny-habit-club/api/models"
)

// FileRepository stores uploaded files (ADR 0004).
type FileRepository interface {
	Create(ctx context.Context, f *models.File) error
	// FindUnused returns the owner's file of that purpose that no check-in
	// uses yet, or ErrNotFound (someone else's or an already used file looks
	// the same as a missing one).
	FindUnused(ctx context.Context, publicID string, ownerID uint, purpose string) (*models.File, error)
	FindByID(ctx context.Context, id uint) (*models.File, error)
	// DeleteUnused removes the file row and queues its object for deletion in
	// one transaction (task 032).
	DeleteUnused(ctx context.Context, f *models.File, at time.Time) error
}
