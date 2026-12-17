package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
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
// check-ins are deleted (and its photo is collected) or waits and then fails
// on the missing club (ErrClubGone). The check-ins and their files go in one
// statement before the club, so the cascade can't take a check-in whose photo
// key was not collected.
func (r *membershipRepository) DeleteClub(ctx context.Context, clubID uint, at time.Time) error {
	return r.db.InTx(ctx, func(ctx context.Context) error {
		var club models.Club
		if err := r.db.Conn(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id").Where("id = ?", clubID).Take(&club).Error; err != nil {
			return mapErr(err)
		}
		if err := r.db.Conn(ctx).Exec(`WITH gone AS (DELETE FROM check_ins WHERE club_id = ? RETURNING file_id),
			photos AS (DELETE FROM files WHERE id IN (SELECT file_id FROM gone WHERE file_id IS NOT NULL)
				RETURNING storage_key)
			INSERT INTO storage_deletions (storage_key, reason, attempts, created_at, next_attempt_at)
			SELECT storage_key, ?, 0, ?, ? FROM photos
			ON CONFLICT (storage_key) DO NOTHING`, clubID, models.DeletionClubDeleted, at, at).Error; err != nil {
			return err
		}
		return r.db.Conn(ctx).Delete(&models.Club{}, clubID).Error
	})
}

// mapClubWriteErr is mapErr for inserts of rows that belong to a club: a
// foreign-key violation on club_id means the club was deleted meanwhile, one
// on file_id that the photo's files row was (ErrFileGone). Other foreign
// keys keep their plain error.
func mapClubWriteErr(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		switch {
		case strings.HasSuffix(pgErr.ConstraintName, "_club_id_fkey"):
			return ErrClubGone
		case pgErr.ConstraintName == "check_ins_file_id_fkey":
			return ErrFileGone
		}
	}
	return mapErr(err)
}
