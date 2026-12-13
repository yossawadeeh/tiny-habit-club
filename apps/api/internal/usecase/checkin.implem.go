package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/models/composeModel"
	"tiny-habit-club/api/shared/constants"
	apperror "tiny-habit-club/api/shared/error"
	"tiny-habit-club/api/shared/utils"
)

const dateLayout = "2006-01-02"

var (
	ErrCheckInDateInvalid   = apperror.BadRequest("CHECKIN_DATE_INVALID", "Check-in ได้เฉพาะวันนี้")
	ErrCheckInMessageLength = apperror.BadRequest("CHECKIN_MESSAGE_LENGTH", "ข้อความต้องยาวไม่เกิน 500 ตัวอักษร")
	ErrCheckInNotFound      = apperror.NotFound("CHECKIN_NOT_FOUND", "ไม่พบ Check-in นี้")
	ErrCheckInCancelClosed  = apperror.Conflict("CHECKIN_CANCEL_CLOSED", "ยกเลิกได้เฉพาะ Check-in ของวันนี้")
)

type checkInUsecase struct {
	clubs    repository.ClubRepository
	checkIns repository.CheckInRepository
	clock    utils.Clock
	cfg      *config.Config
}

// NewCheckInUsecase returns the CheckInUsecase.
func NewCheckInUsecase(cfg *config.Config, clubs repository.ClubRepository, checkIns repository.CheckInRepository, clock utils.Clock) CheckInUsecase {
	return &checkInUsecase{clubs: clubs, checkIns: checkIns, clock: clock, cfg: cfg}
}

func (u *checkInUsecase) Today(ctx context.Context, userID uint, clubPublicID string) (*TodayCheckIn, error) {
	club, err := u.memberClub(ctx, userID, clubPublicID)
	if err != nil {
		return nil, err
	}
	today := utils.Today(u.clock, u.cfg.Location)
	c, err := u.checkIns.FindOnDate(ctx, club.Club.ID, userID, today)
	switch {
	case err == nil:
		return &TodayCheckIn{Today: today, CheckIn: c}, nil
	case errors.Is(err, repository.ErrNotFound):
		return &TodayCheckIn{Today: today}, nil
	default:
		return nil, apperror.Internal(err)
	}
}

func (u *checkInUsecase) Create(ctx context.Context, userID uint, clubPublicID string, in CreateCheckInInput) (*models.CheckIn, bool, error) {
	club, err := u.memberClub(ctx, userID, clubPublicID)
	if err != nil {
		return nil, false, err
	}
	message, err := normalizeCheckInMessage(in.Message)
	if err != nil {
		return nil, false, err
	}
	now := u.clock.Now()
	today := utils.DateIn(now, u.cfg.Location)
	day, err := u.checkInDay(in.Date, today)
	if err != nil {
		return nil, false, err
	}
	c, created, err := u.checkIns.CreateOnce(ctx, &models.CheckIn{
		PublicID: utils.NewPublicID(), ClubID: club.Club.ID, UserID: userID,
		CheckDate: day, Message: message, CreatedAt: now,
	})
	if err != nil {
		return nil, false, apperror.Internal(err)
	}
	return c, created, nil
}

func (u *checkInUsecase) EditMessage(ctx context.Context, userID uint, clubPublicID, checkInPublicID, message string) (*models.CheckIn, error) {
	c, err := u.ownCheckIn(ctx, userID, clubPublicID, checkInPublicID)
	if err != nil {
		return nil, err
	}
	msg, err := normalizeCheckInMessage(message)
	if err != nil {
		return nil, err
	}
	if sameMessage(c.Message, msg) {
		return c, nil
	}
	now := u.clock.Now()
	if err := u.checkIns.UpdateMessage(ctx, c.ID, msg, now); err != nil {
		return nil, apperror.Internal(err)
	}
	c.Message, c.EditedAt = msg, &now
	return c, nil
}

func (u *checkInUsecase) Cancel(ctx context.Context, userID uint, clubPublicID, checkInPublicID string) error {
	c, err := u.ownCheckIn(ctx, userID, clubPublicID, checkInPublicID)
	if err != nil {
		return err
	}
	today := utils.Today(u.clock, u.cfg.Location)
	if c.CheckDate.Format(dateLayout) != today.Format(dateLayout) {
		return ErrCheckInCancelClosed
	}
	if err := u.checkIns.Delete(ctx, c.ID); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

// checkInDay parses the day the member started checking in ("" = today).
func (u *checkInUsecase) checkInDay(date string, today time.Time) (time.Time, error) {
	if date == "" {
		return today, nil
	}
	day, err := time.ParseInLocation(dateLayout, date, u.cfg.Location)
	if err != nil || !day.Equal(today) {
		return time.Time{}, ErrCheckInDateInvalid
	}
	return day, nil
}

// memberClub returns the club if userID is an active member (CLUB_NOT_FOUND otherwise).
func (u *checkInUsecase) memberClub(ctx context.Context, userID uint, clubPublicID string) (*composeModel.ClubSummary, error) {
	club, err := u.clubs.FindForMember(ctx, clubPublicID, userID, utils.Today(u.clock, u.cfg.Location))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrClubNotFound
		}
		return nil, apperror.Internal(err)
	}
	return club, nil
}

// ownCheckIn returns the member's own check-in. Someone else's looks the same
// as a missing one.
func (u *checkInUsecase) ownCheckIn(ctx context.Context, userID uint, clubPublicID, checkInPublicID string) (*models.CheckIn, error) {
	club, err := u.memberClub(ctx, userID, clubPublicID)
	if err != nil {
		return nil, err
	}
	c, err := u.checkIns.FindInClub(ctx, club.Club.ID, checkInPublicID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrCheckInNotFound
		}
		return nil, apperror.Internal(err)
	}
	if c.UserID != userID {
		return nil, ErrCheckInNotFound
	}
	return c, nil
}

// normalizeCheckInMessage trims, maps blank to nil and enforces ≤ 500
// characters counted as graphemes (US-6.1 AC1.1).
func normalizeCheckInMessage(s string) (*string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	if utils.CharCount(s) > constants.CheckInMessageMaxChars {
		return nil, ErrCheckInMessageLength
	}
	return &s, nil
}

func sameMessage(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
