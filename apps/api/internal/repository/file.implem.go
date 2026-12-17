package repository

import (
	"context"
	"time"

	"tiny-habit-club/api/internal/repo"
	"tiny-habit-club/api/models"
)

type fileRepository struct {
	db    *repo.DB
	files *repo.Repository[models.File]
}

// NewFileRepository returns the Postgres-backed FileRepository.
func NewFileRepository(db *repo.DB) FileRepository {
	return &fileRepository{db: db, files: repo.New[models.File](db)}
}

func (r *fileRepository) Create(ctx context.Context, f *models.File) error {
	return mapErr(r.files.Create(ctx, f))
}

func (r *fileRepository) FindUnused(ctx context.Context, publicID string, ownerID uint, purpose string) (*models.File, error) {
	var f models.File
	err := r.db.Conn(ctx).
		Where("public_id = ? AND owner_id = ? AND purpose = ?", publicID, ownerID, purpose).
		Where("NOT EXISTS (SELECT 1 FROM check_ins WHERE check_ins.file_id = files.id)").
		Take(&f).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return &f, nil
}

func (r *fileRepository) FindByID(ctx context.Context, id uint) (*models.File, error) {
	f, err := r.files.FindByID(ctx, id)
	return f, mapErr(err)
}

func (r *fileRepository) DeleteUnused(ctx context.Context, f *models.File, at time.Time) error {
	return r.db.InTx(ctx, func(ctx context.Context) error {
		if err := r.db.Conn(ctx).Delete(&models.File{}, f.ID).Error; err != nil {
			return err
		}
		return enqueueDeletions(r.db.Conn(ctx), []string{f.StorageKey}, models.DeletionUnusedUpload, at)
	})
}
