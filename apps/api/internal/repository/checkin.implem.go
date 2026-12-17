package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm/clause"

	"tiny-habit-club/api/internal/repo"
	"tiny-habit-club/api/models"
)

const dateLayout = "2006-01-02"

type checkInRepository struct {
	db       *repo.DB
	checkIns *repo.Repository[models.CheckIn]
}

// NewCheckInRepository returns the Postgres-backed CheckInRepository.
func NewCheckInRepository(db *repo.DB) CheckInRepository {
	return &checkInRepository{db: db, checkIns: repo.New[models.CheckIn](db)}
}

// CreateOnce relies on the unique (club_id, user_id, check_date) index: the
// driver writes a DATE from the time's own year/month/day, so a Bangkok
// midnight stays that day (checked in checkin.integration_test.go).
//
// If the existing row is cancelled between the insert and the lookup, the
// insert is tried once more instead of failing (task 027).
func (r *checkInRepository) CreateOnce(ctx context.Context, c *models.CheckIn) (*models.CheckIn, bool, error) {
	for attempt := 0; ; attempt++ {
		res := r.db.Conn(ctx).
			Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "club_id"}, {Name: "user_id"}, {Name: "check_date"}},
				DoNothing: true,
			}).
			Create(c)
		if res.Error != nil {
			return nil, false, mapClubWriteErr(res.Error)
		}
		if res.RowsAffected == 1 {
			return c, true, nil
		}
		existing, err := r.FindOnDate(ctx, c.ClubID, c.UserID, c.CheckDate)
		if errors.Is(err, ErrNotFound) && attempt == 0 {
			continue
		}
		return existing, false, err
	}
}

func (r *checkInRepository) FindOnDate(ctx context.Context, clubID, userID uint, day time.Time) (*models.CheckIn, error) {
	var c models.CheckIn
	err := r.db.Conn(ctx).
		Where("club_id = ? AND user_id = ? AND check_date = ?", clubID, userID, day.Format(dateLayout)).
		Take(&c).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return &c, nil
}

func (r *checkInRepository) FindInClub(ctx context.Context, clubID uint, publicID string) (*models.CheckIn, error) {
	c, err := r.checkIns.First(ctx, where("club_id = ? AND public_id = ?", clubID, publicID))
	return c, mapErr(err)
}

func (r *checkInRepository) UpdateMessage(ctx context.Context, id uint, message *string, editedAt time.Time) error {
	return r.db.Conn(ctx).Model(&models.CheckIn{}).Where("id = ?", id).
		Updates(map[string]any{"message": message, "edited_at": editedAt}).Error
}

func (r *checkInRepository) Delete(ctx context.Context, c *models.CheckIn, at time.Time) error {
	return r.db.InTx(ctx, func(ctx context.Context) error {
		tx := r.db.Conn(ctx)
		if err := tx.Delete(&models.CheckIn{}, c.ID).Error; err != nil {
			return err
		}
		if c.FileID == nil {
			return nil
		}
		var f models.File
		if err := tx.Take(&f, *c.FileID).Error; err != nil {
			return mapErr(err)
		}
		if err := tx.Delete(&models.File{}, f.ID).Error; err != nil {
			return err
		}
		return enqueueDeletions(tx, []string{f.StorageKey}, models.DeletionCheckInCancelled, at)
	})
}
