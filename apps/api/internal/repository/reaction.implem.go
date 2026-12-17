package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"tiny-habit-club/api/internal/repo"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/models/composeModel"
)

type reactionRepository struct {
	db        *repo.DB
	reactions *repo.Repository[models.Reaction]
}

// NewReactionRepository returns the Postgres-backed ReactionRepository.
func NewReactionRepository(db *repo.DB) ReactionRepository {
	return &reactionRepository{db: db, reactions: repo.New[models.Reaction](db)}
}

func (r *reactionRepository) Find(ctx context.Context, checkInID, userID uint) (*models.Reaction, error) {
	out, err := r.reactions.First(ctx, where("check_in_id = ? AND user_id = ?", checkInID, userID))
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

// Upsert is one statement on the unique key (check_in_id, user_id), so
// concurrent calls for the same member and check-in end with one row whatever
// the order.
func (r *reactionRepository) Upsert(ctx context.Context, in *models.Reaction) error {
	var stored struct {
		ID        uint
		CreatedAt time.Time
	}
	err := r.db.Conn(ctx).Raw(`INSERT INTO reactions (check_in_id, user_id, emoji, created_at, updated_at)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT (check_in_id, user_id) DO UPDATE SET emoji = EXCLUDED.emoji, updated_at = EXCLUDED.updated_at
RETURNING id, created_at`, in.CheckInID, in.UserID, in.Emoji, in.CreatedAt, in.UpdatedAt).Scan(&stored).Error
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" && pgErr.ConstraintName == "reactions_check_in_id_fkey" {
		return ErrNotFound // the check-in was cancelled
	}
	if err != nil {
		return mapErr(err)
	}
	in.ID, in.CreatedAt = stored.ID, stored.CreatedAt
	return nil
}

func (r *reactionRepository) Delete(ctx context.Context, checkInID, userID uint) error {
	res := r.db.Conn(ctx).Exec("DELETE FROM reactions WHERE check_in_id = ? AND user_id = ?", checkInID, userID)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *reactionRepository) ListForCheckIns(ctx context.Context, checkInIDs []uint) ([]composeModel.ReactionRow, error) {
	if len(checkInIDs) == 0 {
		return nil, nil
	}
	var rows []composeModel.ReactionRow
	err := r.db.Conn(ctx).Raw(`SELECT r.check_in_id, r.user_id, u.public_id, u.display_name, r.emoji
FROM reactions r JOIN users u ON u.id = r.user_id
WHERE r.check_in_id IN ?
ORDER BY r.created_at, r.id`, checkInIDs).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}
