package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm/clause"

	"tiny-habit-club/api/internal/repo"
	"tiny-habit-club/api/models"
)

type userRepository struct {
	db    *repo.DB
	users *repo.Repository[models.User]
}

// NewUserRepository returns the Postgres-backed UserRepository.
func NewUserRepository(db *repo.DB) UserRepository {
	return &userRepository{db: db, users: repo.New[models.User](db)}
}

func (r *userRepository) Create(ctx context.Context, u *models.User) error {
	return mapErr(r.users.Create(ctx, u))
}

// FindByEmail matches case-insensitively (email is CITEXT).
func (r *userRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	u, err := r.users.First(ctx, where("email = ?", email))
	return u, mapErr(err)
}

func (r *userRepository) FindByID(ctx context.Context, id uint) (*models.User, error) {
	u, err := r.users.FindByID(ctx, id)
	return u, mapErr(err)
}

// UpdatePassword also clears must_change_password: the user chose this one.
func (r *userRepository) UpdatePassword(ctx context.Context, id uint, hash string, at time.Time) error {
	return r.update(ctx, id, map[string]any{"password_hash": hash, "password_changed_at": at,
		"must_change_password": false, "updated_at": at})
}

// ResetToTemporary sets the password and the flag and revokes every session
// in one transaction: a failed revoke must not leave a temporary password
// that the old sessions outlive (US-12.1 AC3).
func (r *userRepository) ResetToTemporary(ctx context.Context, id uint, hash string, at time.Time) error {
	db := r.users.DB()
	return db.InTx(ctx, func(ctx context.Context) error {
		if err := r.update(ctx, id, map[string]any{"password_hash": hash, "password_changed_at": at,
			"must_change_password": true, "updated_at": at}); err != nil {
			return err
		}
		return db.Conn(ctx).Model(&models.Session{}).
			Where("user_id = ? AND revoked_at IS NULL", id).
			Update("revoked_at", at).Error
	})
}

func (r *userRepository) UpdateDisplayName(ctx context.Context, id uint, name string, at time.Time) error {
	return r.update(ctx, id, map[string]any{"display_name": name, "updated_at": at})
}

func (r *userRepository) SetAvatarKey(ctx context.Context, id uint, key *string, at time.Time) error {
	return r.db.InTx(ctx, func(ctx context.Context) error {
		var u models.User
		if err := r.db.Conn(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Select("id", "avatar_key").
			Where("id = ?", id).Take(&u).Error; err != nil {
			return mapErr(err)
		}
		if err := r.update(ctx, id, map[string]any{"avatar_key": key, "updated_at": at}); err != nil {
			return err
		}
		if u.AvatarKey == nil || (key != nil && *key == *u.AvatarKey) {
			return nil
		}
		return enqueueDeletions(r.db.Conn(ctx), []string{*u.AvatarKey}, models.DeletionAvatarReplaced, at)
	})
}

func (r *userRepository) update(ctx context.Context, id uint, values map[string]any) error {
	return r.users.Query(ctx).Where("id = ?", id).Updates(values).Error
}

// where builds a repo.Scope from a condition.
func where(query string, args ...any) repo.Scope {
	return func(q *gormDB) *gormDB { return q.Where(query, args...) }
}

// mapErr turns driver errors into repository sentinel errors.
func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, repo.ErrNotFound) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
		return ErrDuplicate
	}
	return err
}
