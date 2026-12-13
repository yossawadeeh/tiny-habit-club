package usecase

import (
	"context"

	"tiny-habit-club/api/models"
)

// FileUsecase stores uploaded images before they are attached to something
// (ADR 0004).
type FileUsecase interface {
	// Upload checks the rate limit (BR-L), validates and processes the image
	// (US-6.1 AC1.2), stores the object and then the files row. If the row
	// can't be saved the object is deleted, so nothing is left half-done.
	Upload(ctx context.Context, userID uint, purpose string, data []byte) (*models.File, error)
}
