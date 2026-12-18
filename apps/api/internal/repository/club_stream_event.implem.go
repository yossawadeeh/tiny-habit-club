package repository

import (
	"context"
	"time"

	"tiny-habit-club/api/internal/repo"
	"tiny-habit-club/api/models"
)

type clubStreamEventRepository struct{ db *repo.DB }

// NewClubStreamEventRepository returns the Postgres-backed ClubStreamEventRepository.
func NewClubStreamEventRepository(db *repo.DB) ClubStreamEventRepository {
	return &clubStreamEventRepository{db: db}
}

// NewTransactor exposes repo.DB.InTx to usecases.
func NewTransactor(db *repo.DB) Transactor { return db }

// LockClub takes FOR NO KEY UPDATE: it waits for, and blocks, other writers
// of the club's log and the club's deletion (FOR UPDATE), but not inserts
// that only reference the club (KEY SHARE through a foreign key).
func (r *clubStreamEventRepository) LockClub(ctx context.Context, clubID uint) error {
	return lockClubRow(ctx, r.db, clubID)
}

// lockClubRow is the club row lock that every writer of a club takes first
// (stream events, chat messages), so they all queue in one order.
func lockClubRow(ctx context.Context, db *repo.DB, clubID uint) error {
	var id uint
	err := db.Conn(ctx).Raw("SELECT id FROM clubs WHERE id = ? FOR NO KEY UPDATE", clubID).Scan(&id).Error
	if err != nil {
		return err
	}
	if id == 0 {
		return ErrClubGone
	}
	return nil
}

func (r *clubStreamEventRepository) Append(ctx context.Context, clubID uint, typ string, payload []byte, at time.Time) (*models.ClubStreamEvent, error) {
	var seq int64
	res := r.db.Conn(ctx).Raw("UPDATE clubs SET event_seq = event_seq + 1 WHERE id = ? RETURNING event_seq", clubID).Scan(&seq)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrClubGone
	}
	ev := &models.ClubStreamEvent{ClubID: clubID, Seq: seq, Type: typ, Payload: payload, CreatedAt: at}
	if err := r.db.Conn(ctx).Create(ev).Error; err != nil {
		return nil, mapClubWriteErr(err)
	}
	return ev, nil
}

func (r *clubStreamEventRepository) After(ctx context.Context, clubID uint, seq int64, limit int) ([]models.ClubStreamEvent, error) {
	var out []models.ClubStreamEvent
	err := r.db.Conn(ctx).Where("club_id = ? AND seq > ?", clubID, seq).Order("seq").Limit(limit).Find(&out).Error
	return out, err
}

func (r *clubStreamEventRepository) LastSeq(ctx context.Context, clubID uint) (int64, error) {
	var seq int64
	res := r.db.Conn(ctx).Raw("SELECT event_seq FROM clubs WHERE id = ?", clubID).Scan(&seq)
	if res.Error != nil {
		return 0, res.Error
	}
	if res.RowsAffected == 0 {
		return 0, ErrClubGone
	}
	return seq, nil
}

func (r *clubStreamEventRepository) DeleteBefore(ctx context.Context, cutoff time.Time) (int64, error) {
	res := r.db.Conn(ctx).Where("created_at < ?", cutoff).Delete(&models.ClubStreamEvent{})
	return res.RowsAffected, res.Error
}
