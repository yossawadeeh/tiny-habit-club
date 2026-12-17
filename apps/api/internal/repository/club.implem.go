package repository

import (
	"context"
	"time"

	"gorm.io/gorm/clause"

	"tiny-habit-club/api/internal/repo"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/models/composeModel"
)

type clubRepository struct{ db *repo.DB }

// NewClubRepository returns the Postgres-backed ClubRepository.
func NewClubRepository(db *repo.DB) ClubRepository {
	return &clubRepository{db: db}
}

func (r *clubRepository) CreateForOwner(ctx context.Context, c *models.Club, g *models.ClubGoal, joinedAt time.Time, maxClubs int) error {
	return r.db.InTx(ctx, func(ctx context.Context) error {
		tx := r.db.Conn(ctx)
		// Serialize this user's membership changes so the limit can't be raced past.
		var u models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").First(&u, c.OwnerID).Error; err != nil {
			return mapErr(err)
		}
		var active int64
		if err := tx.Model(&models.ClubMember{}).Where("user_id = ? AND left_at IS NULL", c.OwnerID).Count(&active).Error; err != nil {
			return err
		}
		if active >= int64(maxClubs) {
			return ErrMembershipLimit
		}
		if err := tx.Create(c).Error; err != nil {
			return mapErr(err)
		}
		g.ClubID = c.ID
		if err := tx.Create(g).Error; err != nil {
			return mapErr(err)
		}
		m := &models.ClubMember{ClubID: c.ID, UserID: c.OwnerID, Role: models.RoleOwner, JoinedAt: joinedAt}
		return mapErr(tx.Create(m).Error)
	})
}

func (r *clubRepository) ListForUser(ctx context.Context, userID uint, today time.Time) ([]composeModel.ClubSummary, error) {
	var rows []struct {
		models.Club
		Role     string
		JoinedAt time.Time
	}
	err := r.db.Conn(ctx).Table("clubs").
		Select("clubs.*, club_members.role, club_members.joined_at").
		Joins("JOIN club_members ON club_members.club_id = clubs.id AND club_members.left_at IS NULL").
		Where("club_members.user_id = ?", userID).
		Order("clubs.created_at").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]composeModel.ClubSummary, len(rows))
	ids := make([]uint, len(rows))
	for i, row := range rows {
		out[i] = composeModel.ClubSummary{Club: row.Club, Role: row.Role, JoinedAt: row.JoinedAt, Today: today}
		ids[i] = row.ID
	}
	if len(rows) == 0 {
		return out, nil
	}
	if err := r.summarizeAll(ctx, out, ids, userID, today); err != nil {
		return nil, err
	}
	return out, nil
}

// summarizeAll fills what summarize fills for many clubs with a fixed number
// of queries (task 029): member counts, every goal, and the viewer's
// check-ins on today. out[i] is the club ids[i].
func (r *clubRepository) summarizeAll(ctx context.Context, out []composeModel.ClubSummary, ids []uint, userID uint, today time.Time) error {
	day := today.Format("2006-01-02")
	var counts []struct {
		ClubID uint
		N      int
	}
	if err := r.db.Conn(ctx).Model(&models.ClubMember{}).Select("club_id, count(*) AS n").
		Where("club_id IN ? AND left_at IS NULL", ids).Group("club_id").Scan(&counts).Error; err != nil {
		return err
	}
	var goals []models.ClubGoal
	if err := r.db.Conn(ctx).Where("club_id IN ?", ids).Order("club_id, effective_from").Find(&goals).Error; err != nil {
		return err
	}
	var mine []models.CheckIn
	if err := r.db.Conn(ctx).Where("club_id IN ? AND user_id = ? AND check_date = ?", ids, userID, day).
		Find(&mine).Error; err != nil {
		return err
	}
	index := make(map[uint]int, len(ids))
	for i, id := range ids {
		index[id] = i
	}
	for _, c := range counts {
		out[index[c.ClubID]].MemberCount = c.N
	}
	inForce := make([]bool, len(ids))
	for _, g := range goals { // ascending by effective_from per club
		s := &out[index[g.ClubID]]
		if g.EffectiveFrom.Format("2006-01-02") <= day {
			s.Goal, inForce[index[g.ClubID]] = g, true
		} else if s.PendingGoal == nil {
			pending := g
			s.PendingGoal = &pending
		}
	}
	for i := range inForce {
		if !inForce[i] { // as summarize: every club has a goal from its start
			return ErrNotFound
		}
	}
	for _, c := range mine {
		ci := c
		out[index[c.ClubID]].MyCheckIn = &ci
	}
	return nil
}

func (r *clubRepository) FindForMember(ctx context.Context, clubPublicID string, userID uint, today time.Time) (*composeModel.ClubSummary, error) {
	var row struct {
		models.Club
		Role     string
		JoinedAt time.Time
	}
	err := r.db.Conn(ctx).Table("clubs").
		Select("clubs.*, club_members.role, club_members.joined_at").
		Joins("JOIN club_members ON club_members.club_id = clubs.id AND club_members.left_at IS NULL").
		Where("clubs.public_id = ? AND club_members.user_id = ?", clubPublicID, userID).
		Take(&row).Error
	if err != nil {
		return nil, mapErr(err)
	}
	s, err := r.summarize(ctx, row.Club, row.Role, userID, today)
	if err != nil {
		return nil, err
	}
	s.JoinedAt = row.JoinedAt
	return &s, nil
}

// summarize adds member count, the goal in force on today, any pending goal
// and, for a viewer (userID != 0), the viewer's check-in on today.
// For one club (FindForMember); ListForUser uses summarizeAll.
func (r *clubRepository) summarize(ctx context.Context, c models.Club, role string, userID uint, today time.Time) (composeModel.ClubSummary, error) {
	s := composeModel.ClubSummary{Club: c, Role: role, Today: today}
	var members int64
	if err := r.db.Conn(ctx).Model(&models.ClubMember{}).
		Where("club_id = ? AND left_at IS NULL", c.ID).Count(&members).Error; err != nil {
		return s, err
	}
	s.MemberCount = int(members)
	day := today.Format("2006-01-02")
	if err := r.db.Conn(ctx).
		Where("club_id = ? AND effective_from <= ?", c.ID, day).
		Order("effective_from DESC").Take(&s.Goal).Error; err != nil {
		return s, mapErr(err)
	}
	var pending models.ClubGoal
	err := r.db.Conn(ctx).
		Where("club_id = ? AND effective_from > ?", c.ID, day).
		Order("effective_from").Take(&pending).Error
	switch mapErr(err) {
	case nil:
		s.PendingGoal = &pending
	case ErrNotFound:
	default:
		return s, err
	}
	if userID != 0 {
		var mine models.CheckIn
		err := r.db.Conn(ctx).
			Where("club_id = ? AND user_id = ? AND check_date = ?", c.ID, userID, day).
			Take(&mine).Error
		switch mapErr(err) {
		case nil:
			s.MyCheckIn = &mine
		case ErrNotFound:
		default:
			return s, err
		}
	}
	return s, nil
}

func (r *clubRepository) UpdateInfo(ctx context.Context, clubID uint, name string, description *string, emoji string, at time.Time) error {
	return r.db.Conn(ctx).Model(&models.Club{}).Where("id = ?", clubID).
		Updates(map[string]any{"name": name, "description": description, "emoji": emoji, "updated_at": at}).Error
}

func (r *clubRepository) ReplacePendingGoal(ctx context.Context, clubID uint, today time.Time, g *models.ClubGoal) error {
	return r.db.InTx(ctx, func(ctx context.Context) error {
		tx := r.db.Conn(ctx)
		if err := tx.Where("club_id = ? AND effective_from > ?", clubID, today.Format("2006-01-02")).
			Delete(&models.ClubGoal{}).Error; err != nil {
			return err
		}
		if g == nil {
			return nil
		}
		g.ClubID = clubID
		return mapClubWriteErr(tx.Create(g).Error)
	})
}

func (r *clubRepository) FindByInviteToken(ctx context.Context, token string, today time.Time) (*composeModel.ClubSummary, error) {
	var c models.Club
	if err := r.db.Conn(ctx).Where("invite_token = ?", token).Take(&c).Error; err != nil {
		return nil, mapErr(err)
	}
	s, err := r.summarize(ctx, c, "", 0, today)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *clubRepository) MemberClubID(ctx context.Context, clubPublicID string, userID uint) (uint, error) {
	var ids []uint
	err := r.db.Conn(ctx).Table("clubs").
		Joins("JOIN club_members ON club_members.club_id = clubs.id AND club_members.left_at IS NULL").
		Where("clubs.public_id = ? AND club_members.user_id = ?", clubPublicID, userID).
		Limit(1).Pluck("clubs.id", &ids).Error
	if err != nil {
		return 0, err
	}
	if len(ids) == 0 {
		return 0, ErrNotFound
	}
	return ids[0], nil
}

func (r *clubRepository) IsActiveMember(ctx context.Context, clubID, userID uint) (bool, error) {
	var n int64
	err := r.db.Conn(ctx).Model(&models.ClubMember{}).
		Where("club_id = ? AND user_id = ? AND left_at IS NULL", clubID, userID).Count(&n).Error
	return n > 0, err
}

// Join locks the club row, then the user row. Club creation only locks the
// user row, so the order (club → user) can't deadlock with it.
// The lock is taken only while the club still has inviteToken, so a Join that
// waited on a reset/remove (which change the token) gets ErrNotFound
// (US-4.2 AC1, US-5.2 AC4).
func (r *clubRepository) Join(ctx context.Context, clubID, userID uint, inviteToken string, at time.Time, maxMembers, maxClubs int) error {
	return r.db.InTx(ctx, func(ctx context.Context) error {
		tx := r.db.Conn(ctx)
		var c models.Club
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").
			Where("id = ? AND invite_token = ?", clubID, inviteToken).Take(&c).Error; err != nil {
			return mapErr(err)
		}
		var u models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").First(&u, userID).Error; err != nil {
			return mapErr(err)
		}
		var already int64
		if err := tx.Model(&models.ClubMember{}).
			Where("club_id = ? AND user_id = ? AND left_at IS NULL", clubID, userID).Count(&already).Error; err != nil {
			return err
		}
		if already > 0 {
			return ErrAlreadyMember
		}
		var members int64
		if err := tx.Model(&models.ClubMember{}).Where("club_id = ? AND left_at IS NULL", clubID).Count(&members).Error; err != nil {
			return err
		}
		if members >= int64(maxMembers) {
			return ErrClubFull
		}
		var clubs int64
		if err := tx.Model(&models.ClubMember{}).Where("user_id = ? AND left_at IS NULL", userID).Count(&clubs).Error; err != nil {
			return err
		}
		if clubs >= int64(maxClubs) {
			return ErrMembershipLimit
		}
		return mapErr(tx.Create(&models.ClubMember{ClubID: clubID, UserID: userID, Role: models.RoleMember, JoinedAt: at}).Error)
	})
}

func (r *clubRepository) SetInviteToken(ctx context.Context, clubID uint, token string, at time.Time) error {
	return mapErr(r.db.Conn(ctx).Model(&models.Club{}).Where("id = ?", clubID).
		Updates(map[string]any{"invite_token": token, "updated_at": at}).Error)
}
