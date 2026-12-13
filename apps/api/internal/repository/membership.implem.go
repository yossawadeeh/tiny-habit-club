package repository

import (
	"context"
	"time"

	"tiny-habit-club/api/internal/repo"
	"tiny-habit-club/api/models"
)

type membershipRepository struct{ db *repo.DB }

// NewMembershipRepository returns the Postgres-backed MembershipRepository.
func NewMembershipRepository(db *repo.DB) MembershipRepository {
	return &membershipRepository{db: db}
}

// Leave is a single conditional UPDATE, so two leaves at once can't both succeed.
func (r *membershipRepository) Leave(ctx context.Context, clubID, userID uint, at time.Time) error {
	res := r.db.Conn(ctx).Model(&models.ClubMember{}).
		Where("club_id = ? AND user_id = ? AND left_at IS NULL AND role = ?", clubID, userID, models.RoleMember).
		Update("left_at", at)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
