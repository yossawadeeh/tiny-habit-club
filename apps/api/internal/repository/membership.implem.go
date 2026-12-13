package repository

import (
	"context"
	"time"

	"gorm.io/gorm/clause"

	"tiny-habit-club/api/internal/repo"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/models/composeModel"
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

func (r *membershipRepository) ListActive(ctx context.Context, clubID uint) ([]composeModel.Member, error) {
	var out []composeModel.Member
	err := r.db.Conn(ctx).Table("club_members").
		Select("users.id AS user_id, users.public_id, users.display_name, users.avatar_key, club_members.role, club_members.joined_at").
		Joins("JOIN users ON users.id = club_members.user_id").
		Where("club_members.club_id = ? AND club_members.left_at IS NULL", clubID).
		Order("club_members.role = 'owner' DESC, club_members.joined_at, club_members.id").
		Scan(&out).Error
	return out, err
}

func (r *membershipRepository) FindActive(ctx context.Context, clubID uint, userPublicID string) (*models.ClubMember, error) {
	var m models.ClubMember
	err := r.db.Conn(ctx).
		Where("club_id = ? AND left_at IS NULL AND user_id = (SELECT id FROM users WHERE public_id = ?)", clubID, userPublicID).
		Take(&m).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return &m, nil
}

func (r *membershipRepository) Remove(ctx context.Context, clubID, userID uint, at time.Time, newInviteToken string) error {
	return r.db.InTx(ctx, func(ctx context.Context) error {
		if err := r.Leave(ctx, clubID, userID, at); err != nil {
			return err
		}
		if newInviteToken == "" {
			return nil
		}
		return mapErr(r.db.Conn(ctx).Model(&models.Club{}).Where("id = ?", clubID).
			Updates(map[string]any{"invite_token": newInviteToken, "updated_at": at}).Error)
	})
}

// DeleteClub locks the club row first: a check-in being inserted takes a KEY
// SHARE lock on it through the foreign key, so it either commits before the
// photo keys are read (and its photo is collected) or waits and then fails on
// the missing club. No photo is left behind without its row.
func (r *membershipRepository) DeleteClub(ctx context.Context, clubID uint) ([]string, error) {
	var keys []string
	err := r.db.InTx(ctx, func(ctx context.Context) error {
		var club models.Club
		if err := r.db.Conn(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id").Where("id = ?", clubID).Take(&club).Error; err != nil {
			return mapErr(err)
		}
		var photos []models.File
		if err := r.db.Conn(ctx).Table("files").Select("files.id, files.storage_key").
			Joins("JOIN check_ins ON check_ins.file_id = files.id").
			Where("check_ins.club_id = ?", clubID).Scan(&photos).Error; err != nil {
			return err
		}
		if err := r.db.Conn(ctx).Delete(&models.Club{}, clubID).Error; err != nil {
			return err
		}
		if len(photos) == 0 {
			return nil
		}
		ids := make([]uint, 0, len(photos))
		keys = make([]string, 0, len(photos))
		for _, f := range photos {
			ids = append(ids, f.ID)
			keys = append(keys, f.StorageKey)
		}
		return r.db.Conn(ctx).Delete(&models.File{}, ids).Error
	})
	if err != nil {
		return nil, err
	}
	return keys, nil
}
