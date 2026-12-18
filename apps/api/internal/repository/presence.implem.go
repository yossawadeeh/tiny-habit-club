package repository

import (
	"context"
	"time"

	"tiny-habit-club/api/internal/repo"
	"tiny-habit-club/api/models"
)

type presenceRepository struct{ db *repo.DB }

// NewPresenceRepository returns the Postgres-backed PresenceRepository.
func NewPresenceRepository(db *repo.DB) PresenceRepository {
	return &presenceRepository{db: db}
}

func (r *presenceRepository) ActiveMembers(ctx context.Context, clubID uint) ([]MemberLastSeen, error) {
	var out []MemberLastSeen
	err := r.db.Conn(ctx).Table("club_members").
		Select("users.id AS user_id, users.public_id, club_members.last_seen_at").
		Joins("JOIN users ON users.id = club_members.user_id").
		Where("club_members.club_id = ? AND club_members.left_at IS NULL", clubID).
		Order("club_members.id").
		Scan(&out).Error
	return out, err
}

func (r *presenceRepository) SetLastSeen(ctx context.Context, clubID, userID uint, at time.Time) error {
	return r.db.Conn(ctx).Model(&models.ClubMember{}).
		Where("club_id = ? AND user_id = ? AND left_at IS NULL AND (last_seen_at IS NULL OR last_seen_at < ?)",
			clubID, userID, at).
		Update("last_seen_at", at).Error
}
