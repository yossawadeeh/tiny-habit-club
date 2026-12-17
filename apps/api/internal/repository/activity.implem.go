package repository

import (
	"context"
	"time"

	"tiny-habit-club/api/internal/repo"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/models/composeModel"
)

type activityRepository struct {
	db         *repo.DB
	activities *repo.Repository[models.Activity]
}

// NewActivityRepository returns the Postgres-backed ActivityRepository.
func NewActivityRepository(db *repo.DB) ActivityRepository {
	return &activityRepository{db: db, activities: repo.New[models.Activity](db)}
}

func (r *activityRepository) Create(ctx context.Context, a *models.Activity) error {
	return mapClubWriteErr(r.activities.Create(ctx, a))
}

func (r *activityRepository) CheckInActivityID(ctx context.Context, checkInID uint) (uint, error) {
	a, err := r.activities.First(ctx, where("type = ? AND check_in_id = ?", models.ActivityCheckIn, checkInID))
	if err != nil {
		return 0, mapErr(err)
	}
	return a.ID, nil
}

func (r *activityRepository) DeleteForCheckIn(ctx context.Context, checkInID uint) (uint, error) {
	var ids []uint
	err := r.db.Conn(ctx).
		Raw("DELETE FROM activities WHERE type = ? AND check_in_id = ? RETURNING id", models.ActivityCheckIn, checkInID).
		Scan(&ids).Error
	if err != nil {
		return 0, err
	}
	if len(ids) == 0 {
		return 0, ErrNotFound
	}
	return ids[0], nil
}

func (r *activityRepository) ReactionActivityID(ctx context.Context, reactionID uint) (uint, error) {
	a, err := r.activities.First(ctx, where("type = ? AND reaction_id = ?", models.ActivityReaction, reactionID))
	if err != nil {
		return 0, mapErr(err)
	}
	return a.ID, nil
}

func (r *activityRepository) DeleteForReaction(ctx context.Context, reactionID uint) (uint, error) {
	var ids []uint
	err := r.db.Conn(ctx).
		Raw("DELETE FROM activities WHERE type = ? AND reaction_id = ? RETURNING id", models.ActivityReaction, reactionID).
		Scan(&ids).Error
	if err != nil {
		return 0, err
	}
	if len(ids) == 0 {
		return 0, ErrNotFound
	}
	return ids[0], nil
}

// activityRow is one row of the feed query: the item, its actor now and its
// check-in now.
type activityRow struct {
	ID               uint
	ClubID           uint
	ActorID          uint
	Type             string
	CheckInID        *uint
	Data             []byte
	CreatedAt        time.Time
	ActorPublicID    string
	ActorDisplayName string
	ActorAvatarKey   *string
	ActorActive      bool
	CiPublicID       *string
	CiCheckDate      *time.Time
	CiMessage        *string
	CiIsBackdated    *bool
	CiFileID         *uint
	CiEditedAt       *time.Time
	CiCreatedAt      *time.Time
	// A reaction item: its emoji now and the check-in reacted to, with its owner.
	ReactionEmoji       *string
	TargetPublicID      *string
	TargetUserID        *uint
	TargetOwnerPublicID *string
	TargetOwnerName     *string
}

const activitySelect = "a.id, a.club_id, a.actor_id, a.type, a.check_in_id, a.data, a.created_at, " +
	"u.public_id AS actor_public_id, u.display_name AS actor_display_name, u.avatar_key AS actor_avatar_key, " +
	"EXISTS (SELECT 1 FROM club_members m WHERE m.club_id = a.club_id AND m.user_id = a.actor_id " +
	"AND m.left_at IS NULL) AS actor_active, " +
	"c.public_id AS ci_public_id, c.check_date AS ci_check_date, c.message AS ci_message, " +
	"c.is_backdated AS ci_is_backdated, c.file_id AS ci_file_id, c.edited_at AS ci_edited_at, " +
	"c.created_at AS ci_created_at, " +
	"r.emoji AS reaction_emoji, t.public_id AS target_public_id, t.user_id AS target_user_id, " +
	"tu.public_id AS target_owner_public_id, tu.display_name AS target_owner_name"

func (r *activityRepository) query(ctx context.Context) *gormDB {
	return r.db.Conn(ctx).Table("activities a").Select(activitySelect).
		Joins("JOIN users u ON u.id = a.actor_id").
		// A check-in item shows its check-in; a reaction item the check-in it was
		// given to (t), the owner of that (tu) and the reaction's emoji (r).
		Joins("LEFT JOIN check_ins c ON c.id = a.check_in_id AND a.type = ?", models.ActivityCheckIn).
		Joins("LEFT JOIN reactions r ON r.id = a.reaction_id").
		Joins("LEFT JOIN check_ins t ON t.id = a.check_in_id AND a.type = ?", models.ActivityReaction).
		Joins("LEFT JOIN users tu ON tu.id = t.user_id")
}

func (r *activityRepository) List(ctx context.Context, clubID, before uint, limit int) ([]composeModel.ActivityItem, error) {
	q := r.query(ctx).Where("a.club_id = ?", clubID)
	if before > 0 {
		q = q.Where("a.id < ?", before)
	}
	var rows []activityRow
	if err := q.Order("a.id DESC").Limit(limit).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]composeModel.ActivityItem, 0, len(rows))
	for i := range rows {
		out = append(out, rows[i].item())
	}
	return out, nil
}

func (r *activityRepository) Find(ctx context.Context, clubID, id uint) (*composeModel.ActivityItem, error) {
	var rows []activityRow
	if err := r.query(ctx).Where("a.club_id = ? AND a.id = ?", clubID, id).Limit(1).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, ErrNotFound
	}
	it := rows[0].item()
	return &it, nil
}

func (row *activityRow) item() composeModel.ActivityItem {
	it := composeModel.ActivityItem{
		Activity: models.Activity{ID: row.ID, ClubID: row.ClubID, ActorID: row.ActorID, Type: row.Type,
			CheckInID: row.CheckInID, Data: row.Data, CreatedAt: row.CreatedAt},
		Actor: composeModel.ActivityActor{UserID: row.ActorID, PublicID: row.ActorPublicID,
			DisplayName: row.ActorDisplayName, AvatarKey: row.ActorAvatarKey, Active: row.ActorActive},
	}
	if row.CheckInID != nil && row.CiPublicID != nil {
		it.CheckIn = &models.CheckIn{ID: *row.CheckInID, PublicID: *row.CiPublicID, ClubID: row.ClubID,
			UserID: row.ActorID, Message: row.CiMessage, FileID: row.CiFileID, EditedAt: row.CiEditedAt}
		if row.CiCheckDate != nil {
			it.CheckIn.CheckDate = *row.CiCheckDate
		}
		if row.CiIsBackdated != nil {
			it.CheckIn.IsBackdated = *row.CiIsBackdated
		}
		if row.CiCreatedAt != nil {
			it.CheckIn.CreatedAt = *row.CiCreatedAt
		}
	}
	if row.ReactionEmoji != nil && row.TargetPublicID != nil && row.TargetUserID != nil &&
		row.TargetOwnerPublicID != nil && row.TargetOwnerName != nil {
		it.Reaction = &composeModel.ActivityReaction{Emoji: *row.ReactionEmoji, CheckInPublicID: *row.TargetPublicID,
			OwnerUserID: *row.TargetUserID, OwnerPublicID: *row.TargetOwnerPublicID, OwnerName: *row.TargetOwnerName}
	}
	return it
}
