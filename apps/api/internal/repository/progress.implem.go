package repository

import (
	"context"
	"time"

	"tiny-habit-club/api/internal/repo"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/models/composeModel"
)

type progressRepository struct{ db *repo.DB }

// NewProgressRepository returns the Postgres-backed ProgressRepository.
func NewProgressRepository(db *repo.DB) ProgressRepository {
	return &progressRepository{db: db}
}

func (r *progressRepository) Goals(ctx context.Context, clubIDs []uint) (map[uint][]models.ClubGoal, error) {
	out := make(map[uint][]models.ClubGoal, len(clubIDs))
	if len(clubIDs) == 0 {
		return out, nil
	}
	var rows []models.ClubGoal
	if err := r.db.Conn(ctx).Where("club_id IN ?", clubIDs).
		Order("club_id, effective_from, id").Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, g := range rows {
		out[g.ClubID] = append(out[g.ClubID], g)
	}
	return out, nil
}

func (r *progressRepository) ActiveMembers(ctx context.Context, clubID uint) ([]composeModel.Member, error) {
	var rows []composeModel.Member
	err := r.db.Conn(ctx).Table("club_members").
		Select("users.id AS user_id, users.public_id, users.display_name, users.avatar_key, club_members.role, club_members.joined_at").
		Joins("JOIN users ON users.id = club_members.user_id").
		Where("club_members.club_id = ? AND club_members.left_at IS NULL", clubID).
		Order("club_members.joined_at").
		Scan(&rows).Error
	return rows, err
}

func (r *progressRepository) CheckIns(ctx context.Context, clubIDs, userIDs []uint, since time.Time) ([]models.CheckIn, error) {
	if len(clubIDs) == 0 || len(userIDs) == 0 {
		return nil, nil
	}
	var rows []models.CheckIn
	err := r.db.Conn(ctx).
		Where("club_id IN ? AND user_id IN ? AND check_date >= ?", clubIDs, userIDs, since.Format(dateLayout)).
		Order("created_at").Find(&rows).Error
	return rows, err
}

func (r *progressRepository) CheckedInCounts(ctx context.Context, clubIDs []uint, day time.Time) (map[uint]int, error) {
	out := make(map[uint]int, len(clubIDs))
	if len(clubIDs) == 0 {
		return out, nil
	}
	var rows []struct {
		ClubID uint
		N      int
	}
	err := r.db.Conn(ctx).Table("check_ins").
		Select("check_ins.club_id, COUNT(*) AS n").
		Joins("JOIN club_members ON club_members.club_id = check_ins.club_id AND club_members.user_id = check_ins.user_id AND club_members.left_at IS NULL").
		Where("check_ins.club_id IN ? AND check_ins.check_date = ?", clubIDs, day.Format(dateLayout)).
		Group("check_ins.club_id").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.ClubID] = row.N
	}
	return out, nil
}

func (r *progressRepository) Memberships(ctx context.Context, clubID uint, userPublicID string) (*composeModel.MemberJoins, error) {
	var rows []struct {
		models.ClubMember
		PublicID    string
		DisplayName string
		AvatarKey   *string
	}
	err := r.db.Conn(ctx).Table("club_members").
		Select("club_members.*, users.public_id, users.display_name, users.avatar_key").
		Joins("JOIN users ON users.id = club_members.user_id").
		Where("club_members.club_id = ? AND users.public_id = ?", clubID, userPublicID).
		Order("club_members.joined_at, club_members.id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, ErrNotFound
	}
	out := &composeModel.MemberJoins{
		UserID: rows[0].UserID, PublicID: rows[0].PublicID,
		DisplayName: rows[0].DisplayName, AvatarKey: rows[0].AvatarKey,
	}
	for _, row := range rows {
		out.Joins = append(out.Joins, row.ClubMember)
	}
	return out, nil
}
