package usecase

import (
	"context"
	"errors"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/models/composeModel"
	"tiny-habit-club/api/shared/constants"
	apperror "tiny-habit-club/api/shared/error"
	"tiny-habit-club/api/shared/utils"
)

var (
	ErrClubNameLength        = apperror.BadRequest("CLUB_NAME_LENGTH", "ชื่อ Club ต้องยาว 1–50 ตัวอักษร")
	ErrClubDescriptionLength = apperror.BadRequest("CLUB_DESCRIPTION_LENGTH", "คำอธิบายต้องยาวไม่เกิน 300 ตัวอักษร")
	ErrClubEmojiInvalid      = apperror.BadRequest("CLUB_EMOJI_INVALID", "กรุณาเลือก Emoji จากชุดที่มีให้")
	ErrGoalInvalid           = apperror.BadRequest("GOAL_INVALID", "เป้าหมายไม่ถูกต้อง: ต่อสัปดาห์ 1–7 ครั้ง หรือต่อเดือน 1–28 ครั้ง")
	ErrClubLimit             = apperror.Conflict("CLUB_LIMIT", "คุณเป็นสมาชิกครบ 20 Club แล้ว ออกจาก Club เดิมก่อนจึงจะสร้างหรือเข้าร่วม Club ใหม่ได้")
	ErrClubCreateLimit       = apperror.TooManyRequests("CLUB_CREATE_LIMIT", "วันนี้สร้าง Club ครบ 10 Club แล้ว ลองใหม่พรุ่งนี้")
	ErrClubNotFound          = apperror.NotFound("CLUB_NOT_FOUND", "ไม่พบ Club นี้ หรือคุณไม่ได้เป็นสมาชิก")
	ErrClubOwnerOnly         = apperror.Forbidden("CLUB_OWNER_ONLY", "เฉพาะเจ้าของ Club เท่านั้นที่ทำได้")
	ErrInviteInvalid         = apperror.NotFound("INVITE_INVALID", "ลิงก์นี้ใช้ไม่ได้ ขอลิงก์ใหม่จากเพื่อน")
	ErrClubFull              = apperror.Conflict("CLUB_FULL", "Club นี้เต็มแล้ว")
)

const rateActionClubCreate = "club_create"

type clubUsecase struct {
	clubs  repository.ClubRepository
	limits repository.RateLimitRepository
	clock  utils.Clock
	cfg    *config.Config
	stream *ClubEventLog
	acts   repository.ActivityRepository
}

// NewClubUsecase returns the ClubUsecase. Joining, editing the club and
// changing the goal write their feed item and stream event in the same
// transaction as the change (task 022).
func NewClubUsecase(cfg *config.Config, clubs repository.ClubRepository, limits repository.RateLimitRepository, clock utils.Clock,
	stream *ClubEventLog, acts repository.ActivityRepository) ClubUsecase {
	return &clubUsecase{clubs: clubs, limits: limits, clock: clock, cfg: cfg, stream: stream, acts: acts}
}

// NormalizeClubText trims and validates name (1–50) and description (≤300, empty → nil).
func NormalizeClubText(name, description string) (string, *string, error) {
	name = utils.TrimText(name)
	if n := utils.CharCount(name); n < 1 || n > constants.ClubNameMaxChars {
		return "", nil, ErrClubNameLength
	}
	description = utils.TrimText(description)
	if utils.CharCount(description) > constants.ClubDescriptionMaxChars {
		return "", nil, ErrClubDescriptionLength
	}
	var desc *string
	if description != "" {
		desc = &description
	}
	return name, desc, nil
}

// NormalizeClubEmoji returns the default for "" and rejects emoji outside the set.
func NormalizeClubEmoji(e string) (string, error) {
	if e == "" {
		return constants.DefaultClubEmoji, nil
	}
	for _, x := range constants.ClubEmojis {
		if x.Emoji == e {
			return e, nil
		}
	}
	return "", ErrClubEmojiInvalid
}

// NormalizeGoal validates BR-G1; a daily goal is always 1 per day.
func NormalizeGoal(goalType string, target int) (string, int, error) {
	switch goalType {
	case models.GoalDaily:
		return goalType, 1, nil
	case models.GoalWeekly:
		if target >= 1 && target <= 7 {
			return goalType, target, nil
		}
	case models.GoalMonthly:
		if target >= 1 && target <= 28 {
			return goalType, target, nil
		}
	}
	return "", 0, ErrGoalInvalid
}

func (u *clubUsecase) Create(ctx context.Context, userID uint, in CreateClubInput) (*composeModel.ClubSummary, error) {
	name, desc, err := NormalizeClubText(in.Name, in.Description)
	if err != nil {
		return nil, err
	}
	emoji, err := NormalizeClubEmoji(in.Emoji)
	if err != nil {
		return nil, err
	}
	goalType, target, err := NormalizeGoal(in.GoalType, in.GoalTarget)
	if err != nil {
		return nil, err
	}

	now := u.clock.Now()
	today := utils.DateIn(now, u.cfg.Location)
	invite, err := newInviteToken()
	if err != nil {
		return nil, apperror.Internal(err)
	}
	club := &models.Club{
		PublicID: utils.NewPublicID(), Name: name, Description: desc, Emoji: emoji,
		OwnerID: userID, InviteToken: invite, StartDate: today, CreatedAt: now, UpdatedAt: now,
	}
	goal := &models.ClubGoal{GoalType: goalType, Target: target, EffectiveFrom: today, CreatedAt: now}
	// Only successful creates count (BR-L, task 008); count, create and
	// record happen under one lock so parallel requests can't overshoot.
	allowed, err := u.limits.ConsumeOnSuccess(ctx, userID, rateActionClubCreate, today.Add(-1), constants.MaxClubCreatesPerDay, now,
		func(ctx context.Context) error {
			return u.clubs.CreateForOwner(ctx, club, goal, now, constants.MaxClubsPerUser)
		})
	switch {
	case errors.Is(err, repository.ErrMembershipLimit):
		return nil, ErrClubLimit
	case err != nil:
		return nil, apperror.Internal(err)
	case !allowed:
		return nil, ErrClubCreateLimit
	}
	return u.Get(ctx, userID, club.PublicID)
}

func (u *clubUsecase) ListMine(ctx context.Context, userID uint) ([]composeModel.ClubSummary, error) {
	list, err := u.clubs.ListForUser(ctx, userID, utils.Today(u.clock, u.cfg.Location))
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return list, nil
}

func (u *clubUsecase) Get(ctx context.Context, userID uint, clubPublicID string) (*composeModel.ClubSummary, error) {
	s, err := u.clubs.FindForMember(ctx, clubPublicID, userID, utils.Today(u.clock, u.cfg.Location))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrClubNotFound
		}
		return nil, apperror.Internal(err)
	}
	return s, nil
}

func (u *clubUsecase) UpdateInfo(ctx context.Context, userID uint, clubPublicID string, in UpdateClubInput) (*composeModel.ClubSummary, error) {
	club, err := u.ownedClub(ctx, userID, clubPublicID)
	if err != nil {
		return nil, err
	}
	name, desc, err := NormalizeClubText(in.Name, in.Description)
	if err != nil {
		return nil, err
	}
	emoji, err := NormalizeClubEmoji(in.Emoji)
	if err != nil {
		return nil, err
	}
	now := u.clock.Now()
	err = u.stream.Record(ctx, club.Club.ID, func(ctx context.Context) (*StreamChange, error) {
		// Compare with the club as it is under the lock, so two saves at once
		// each name what they really changed.
		cur, err := u.clubs.FindForMember(ctx, clubPublicID, userID, utils.DateIn(now, u.cfg.Location))
		if err != nil {
			return nil, err
		}
		fields := changedClubFields(&cur.Club, name, desc, emoji)
		if len(fields) == 0 { // nothing changed: no item (US-9.1)
			return nil, nil
		}
		if err := u.clubs.UpdateInfo(ctx, club.Club.ID, name, desc, emoji, now); err != nil {
			return nil, err
		}
		return addActivity(ctx, u.acts, club.Club.ID, userID, models.ActivityClubUpdated, models.StreamClubUpdated,
			&models.ActivityData{Fields: fields}, now)
	})
	if errors.Is(err, repository.ErrClubGone) || errors.Is(err, repository.ErrNotFound) { // deleted or left a moment ago
		return nil, ErrClubNotFound
	}
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return u.Get(ctx, userID, clubPublicID)
}

// changedClubFields lists, in a fixed order, what differs between the club
// and the saved name, description and emoji.
func changedClubFields(c *models.Club, name string, description *string, emoji string) []string {
	var out []string
	if c.Name != name {
		out = append(out, models.ClubFieldName)
	}
	if (c.Description == nil) != (description == nil) || (c.Description != nil && *c.Description != *description) {
		out = append(out, models.ClubFieldDescription)
	}
	if c.Emoji != emoji {
		out = append(out, models.ClubFieldEmoji)
	}
	return out
}

// ChangeGoal: the new goal starts with the next period of the CURRENT goal type,
// even when the type changes (US-3.2 AC2). The partial first period of a new
// type is handled by progress (BR-G5/G6). Only one pending goal is kept; a new
// change replaces it, and changing back to the current goal cancels it.
func (u *clubUsecase) ChangeGoal(ctx context.Context, userID uint, clubPublicID, goalType string, target int) (*composeModel.ClubSummary, error) {
	club, err := u.ownedClub(ctx, userID, clubPublicID)
	if err != nil {
		return nil, err
	}
	goalType, target, err = NormalizeGoal(goalType, target)
	if err != nil {
		return nil, err
	}
	now := u.clock.Now()
	today := utils.DateIn(now, u.cfg.Location)
	err = u.stream.Record(ctx, club.Club.ID, func(ctx context.Context) (*StreamChange, error) {
		// Decide against the goals as they are under the lock.
		cur, err := u.clubs.FindForMember(ctx, clubPublicID, userID, today)
		if err != nil {
			return nil, err
		}
		var pending *models.ClubGoal
		var item *models.ActivityData
		itemType := models.ActivityGoalPending
		if goalType != cur.Goal.GoalType || target != cur.Goal.Target {
			pending = &models.ClubGoal{
				GoalType: goalType, Target: target, CreatedAt: now,
				EffectiveFrom: utils.NextPeriodStart(cur.Goal.GoalType, today),
			}
			if p := cur.PendingGoal; p != nil && p.GoalType == goalType && p.Target == target &&
				p.EffectiveFrom.Format(dateLayout) == pending.EffectiveFrom.Format(dateLayout) { // the same pending goal again
				return nil, nil
			}
			item = &models.ActivityData{GoalType: goalType, Target: target, EffectiveFrom: pending.EffectiveFrom.Format(dateLayout)}
		} else {
			if cur.PendingGoal == nil { // already the goal, nothing pending to cancel
				return nil, nil
			}
			// Back to the current goal cancels the pending one; its own item stays ([C #37]).
			itemType = models.ActivityGoalCanceled
			item = &models.ActivityData{GoalType: cur.Goal.GoalType, Target: cur.Goal.Target}
		}
		if err := u.clubs.ReplacePendingGoal(ctx, club.Club.ID, today, pending); err != nil {
			return nil, err
		}
		return addActivity(ctx, u.acts, club.Club.ID, userID, itemType, models.StreamClubUpdated, item, now)
	})
	if errors.Is(err, repository.ErrClubGone) || errors.Is(err, repository.ErrNotFound) { // deleted or left a moment ago
		return nil, ErrClubNotFound
	}
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return u.Get(ctx, userID, clubPublicID)
}

// ownedClub returns the club if userID is its owner: non-members get
// CLUB_NOT_FOUND, members get CLUB_OWNER_ONLY.
func (u *clubUsecase) ownedClub(ctx context.Context, userID uint, clubPublicID string) (*composeModel.ClubSummary, error) {
	club, err := u.Get(ctx, userID, clubPublicID)
	if err != nil {
		return nil, err
	}
	if club.Role != models.RoleOwner {
		return nil, ErrClubOwnerOnly
	}
	return club, nil
}

func (u *clubUsecase) PreviewInvite(ctx context.Context, token string, userID uint) (*InvitePreview, error) {
	club, err := u.clubByInvite(ctx, token)
	if err != nil {
		return nil, err
	}
	p := &InvitePreview{Club: *club}
	if userID != 0 {
		if p.IsMember, err = u.clubs.IsActiveMember(ctx, club.Club.ID, userID); err != nil {
			return nil, apperror.Internal(err)
		}
	}
	return p, nil
}

func (u *clubUsecase) Join(ctx context.Context, userID uint, token string) (*composeModel.ClubSummary, error) {
	club, err := u.clubByInvite(ctx, token)
	if err != nil {
		return nil, err
	}
	now := u.clock.Now()
	// The join, its feed item and its stream event commit together. A user who
	// is a member already (AC4) gets ErrAlreadyMember before anything is
	// written: no item, no event.
	err = u.stream.Record(ctx, club.Club.ID, func(ctx context.Context) (*StreamChange, error) {
		err := u.clubs.Join(ctx, club.Club.ID, userID, token, now, constants.MaxMembersPerClub, constants.MaxClubsPerUser)
		if err != nil {
			return nil, err
		}
		return addActivity(ctx, u.acts, club.Club.ID, userID, models.ActivityMemberJoined, models.StreamMemberJoined, nil, now)
	})
	switch {
	case err == nil, errors.Is(err, repository.ErrAlreadyMember):
		return u.Get(ctx, userID, club.Club.PublicID)
	case errors.Is(err, repository.ErrClubFull):
		return nil, ErrClubFull
	case errors.Is(err, repository.ErrMembershipLimit):
		return nil, ErrClubLimit
	case errors.Is(err, repository.ErrNotFound), errors.Is(err, repository.ErrClubGone): // reset, or the club was deleted
		return nil, ErrInviteInvalid
	default:
		return nil, apperror.Internal(err)
	}
}

func (u *clubUsecase) ResetInvite(ctx context.Context, userID uint, clubPublicID string) (*composeModel.ClubSummary, error) {
	club, err := u.ownedClub(ctx, userID, clubPublicID)
	if err != nil {
		return nil, err
	}
	token, err := newInviteToken()
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if err := u.clubs.SetInviteToken(ctx, club.Club.ID, token, u.clock.Now()); err != nil {
		return nil, apperror.Internal(err)
	}
	return u.Get(ctx, userID, clubPublicID)
}

// clubByInvite: a reset, unknown or deleted-club link all get the same error
// so the reason is not revealed (US-4.3 AC6).
func (u *clubUsecase) clubByInvite(ctx context.Context, token string) (*composeModel.ClubSummary, error) {
	if token == "" {
		return nil, ErrInviteInvalid
	}
	club, err := u.clubs.FindByInviteToken(ctx, token, utils.Today(u.clock, u.cfg.Location))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrInviteInvalid
		}
		return nil, apperror.Internal(err)
	}
	return club, nil
}

// newInviteToken returns 128 random bits, URL-safe (US-4.1 AC4).
func newInviteToken() (string, error) {
	return utils.NewRandomToken(16)
}
