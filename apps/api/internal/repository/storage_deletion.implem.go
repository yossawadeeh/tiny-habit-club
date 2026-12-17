package repository

import (
	"context"
	"time"

	"gorm.io/gorm/clause"

	"tiny-habit-club/api/internal/repo"
	"tiny-habit-club/api/models"
)

type storageDeletionRepository struct {
	db *repo.DB
}

// NewStorageDeletionRepository returns the Postgres-backed StorageDeletionRepository.
func NewStorageDeletionRepository(db *repo.DB) StorageDeletionRepository {
	return &storageDeletionRepository{db: db}
}

func (r *storageDeletionRepository) Enqueue(ctx context.Context, keys []string, reason string, at time.Time) error {
	return enqueueDeletions(r.db.Conn(ctx), keys, reason, at)
}

// enqueueDeletions writes outbox rows with tx, so callers inside a
// transaction queue the objects atomically with dropping their references.
func enqueueDeletions(tx *gormDB, keys []string, reason string, at time.Time) error {
	if len(keys) == 0 {
		return nil
	}
	rows := make([]models.StorageDeletion, len(keys))
	for i, k := range keys {
		rows[i] = models.StorageDeletion{StorageKey: k, Reason: reason, CreatedAt: at, NextAttemptAt: at}
	}
	return tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "storage_key"}}, DoNothing: true}).
		Create(&rows).Error
}

func (r *storageDeletionRepository) ProcessDue(ctx context.Context, now time.Time, limit int,
	del func(ctx context.Context, keys []string) map[string]string,
	backoff func(attempts int) time.Duration) (int, error) {
	var rows []models.StorageDeletion
	err := r.db.InTx(ctx, func(ctx context.Context) error {
		tx := r.db.Conn(ctx)
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Where("next_attempt_at <= ?", now).Order("next_attempt_at, id").Limit(limit).
			Find(&rows).Error; err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}
		keys := make([]string, len(rows))
		for i, row := range rows {
			keys[i] = row.StorageKey
		}
		failed := del(ctx, keys)
		var done []uint
		for _, row := range rows {
			reason, bad := failed[row.StorageKey]
			if !bad {
				done = append(done, row.ID)
				continue
			}
			attempts := row.Attempts + 1
			if err := tx.Model(&models.StorageDeletion{}).Where("id = ?", row.ID).Updates(map[string]any{
				"attempts": attempts, "last_error": reason, "next_attempt_at": now.Add(backoff(attempts)),
			}).Error; err != nil {
				return err
			}
		}
		if len(done) > 0 {
			return tx.Delete(&models.StorageDeletion{}, done).Error
		}
		return nil
	})
	return len(rows), err
}

func (r *storageDeletionRepository) SweepUnusedFiles(ctx context.Context, olderThan, at time.Time) (int, error) {
	res := r.db.Conn(ctx).Exec(`WITH gone AS (
			DELETE FROM files WHERE created_at < ?
			AND NOT EXISTS (SELECT 1 FROM check_ins WHERE check_ins.file_id = files.id)
			RETURNING storage_key)
		INSERT INTO storage_deletions (storage_key, reason, attempts, created_at, next_attempt_at)
		SELECT storage_key, ?, 0, ?, ? FROM gone
		ON CONFLICT (storage_key) DO NOTHING`, olderThan, models.DeletionUnusedUpload, at, at)
	return int(res.RowsAffected), res.Error
}

func (r *storageDeletionRepository) Unreferenced(ctx context.Context, keys []string) ([]string, error) {
	if len(keys) == 0 {
		return nil, nil
	}
	var used []string
	if err := r.db.Conn(ctx).Raw(`SELECT storage_key FROM files WHERE storage_key IN ?
		UNION SELECT avatar_key FROM users WHERE avatar_key IN ?
		UNION SELECT storage_key FROM storage_deletions WHERE storage_key IN ?`, keys, keys, keys).
		Scan(&used).Error; err != nil {
		return nil, err
	}
	seen := make(map[string]bool, len(used))
	for _, k := range used {
		seen[k] = true
	}
	var out []string
	for _, k := range keys {
		if !seen[k] {
			out = append(out, k)
		}
	}
	return out, nil
}

func (r *storageDeletionRepository) Pending(ctx context.Context, keys []string) ([]models.StorageDeletion, error) {
	var rows []models.StorageDeletion
	err := r.db.Conn(ctx).Where("storage_key IN ?", keys).Order("id").Find(&rows).Error
	return rows, err
}
