package usecase

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
	"tiny-habit-club/api/models/composeModel"
	"tiny-habit-club/api/shared/constants"
	apperror "tiny-habit-club/api/shared/error"
	"tiny-habit-club/api/shared/utils"
	"tiny-habit-club/api/third-party/storage"
)

const dateLayout = "2006-01-02"

var (
	ErrCheckInDateInvalid   = apperror.BadRequest("CHECKIN_DATE_INVALID", "Check-in ได้เฉพาะวันนี้ หรือย้อนหลังเมื่อวาน")
	ErrCheckInBackdateEarly = apperror.BadRequest("CHECKIN_BACKDATE_TOO_EARLY", "ย้อนหลังไปก่อนวันที่เข้าร่วม Club ไม่ได้")
	ErrCheckInMessageLength = apperror.BadRequest("CHECKIN_MESSAGE_LENGTH", "ข้อความต้องยาวไม่เกิน 500 ตัวอักษร")
	ErrCheckInNotFound      = apperror.NotFound("CHECKIN_NOT_FOUND", "ไม่พบ Check-in นี้")
	ErrCheckInCancelClosed  = apperror.Conflict("CHECKIN_CANCEL_CLOSED", "ยกเลิกได้เฉพาะ Check-in ของวันนี้และเมื่อวาน")
	ErrCheckInFileInvalid   = apperror.BadRequest("CHECKIN_FILE_INVALID", "ใช้รูปนี้ไม่ได้ กรุณาเลือกรูปใหม่")
	ErrPhotoNotFound        = apperror.NotFound("PHOTO_NOT_FOUND", "ไม่พบรูปนี้")
)

// CheckInPhotoURLTTL: the photo route checks membership on every request and
// hands out a URL that stops working a minute later (ADR 0004, E20).
const CheckInPhotoURLTTL = 60 * time.Second

type checkInUsecase struct {
	clubs      repository.ClubRepository
	checkIns   repository.CheckInRepository
	activities repository.ActivityRepository
	files      repository.FileRepository
	storage    storage.Storage
	clock      utils.Clock
	cfg        *config.Config
	log        *zap.Logger
	stream     *ClubEventLog
}

// NewCheckInUsecase returns the CheckInUsecase. Every change is logged to the
// club's stream (task 020) and its activity feed (task 021) in its own
// transaction.
func NewCheckInUsecase(cfg *config.Config, clubs repository.ClubRepository, checkIns repository.CheckInRepository,
	activities repository.ActivityRepository, files repository.FileRepository, st storage.Storage, clock utils.Clock,
	log *zap.Logger, stream *ClubEventLog) CheckInUsecase {
	return &checkInUsecase{clubs: clubs, checkIns: checkIns, activities: activities, files: files, storage: st,
		clock: clock, cfg: cfg, log: log, stream: stream}
}

// checkInChange is the stream event of a change to c by its member.
// activityID is the check-in's feed item (0 = none), so the feed can add,
// update or remove it in place without a duplicate (task 021).
func checkInChange(typ string, c *models.CheckIn, activityID uint) *StreamChange {
	fields := map[string]string{"checkInId": c.PublicID, "date": c.CheckDate.Format(dateLayout)}
	if activityID != 0 {
		fields["activityId"] = strconv.FormatUint(uint64(activityID), 10)
	}
	return &StreamChange{Type: typ, ActorID: c.UserID, Fields: fields}
}

// checkInActivityID is the check-in's feed item, 0 if it has none.
func (u *checkInUsecase) checkInActivityID(ctx context.Context, checkInID uint) (uint, error) {
	id, err := u.activities.CheckInActivityID(ctx, checkInID)
	if errors.Is(err, repository.ErrNotFound) {
		return 0, nil
	}
	return id, err
}

// stillMember is the membership check again under the club's lock: while the
// change waited for it, the member may have left or been removed (BR-M6), and
// then nothing may be written.
func (u *checkInUsecase) stillMember(ctx context.Context, clubID, userID uint) error {
	active, err := u.clubs.IsActiveMember(ctx, clubID, userID)
	if err != nil {
		return err
	}
	if !active {
		return ErrClubNotFound
	}
	return nil
}

// mapStreamErr: CLUB_NOT_FOUND if the club was deleted while the change
// waited for its lock, else an internal error.
func mapStreamErr(err error) error {
	if _, ok := apperror.As(err); ok { // already an answer, e.g. the member left meanwhile
		return err
	}
	if errors.Is(err, repository.ErrClubGone) {
		return ErrClubNotFound
	}
	return apperror.Internal(err)
}

func (u *checkInUsecase) Today(ctx context.Context, userID uint, clubPublicID string) (*TodayCheckIn, error) {
	club, err := u.memberClub(ctx, userID, clubPublicID)
	if err != nil {
		return nil, err
	}
	today := utils.Today(u.clock, u.cfg.Location)
	out := &TodayCheckIn{Today: today, Yesterday: today.AddDate(0, 0, -1)}
	out.CanBackdate = canBackdate(club, out.Yesterday, u.cfg.Location)
	if out.CheckIn, err = u.findOnDate(ctx, club.Club.ID, userID, today); err != nil {
		return nil, err
	}
	if out.YesterdayCheckIn, err = u.findOnDate(ctx, club.Club.ID, userID, out.Yesterday); err != nil {
		return nil, err
	}
	return out, nil
}

// findOnDate is the member's check-in on day, nil if there is none.
func (u *checkInUsecase) findOnDate(ctx context.Context, clubID, userID uint, day time.Time) (*models.CheckIn, error) {
	c, err := u.checkIns.FindOnDate(ctx, clubID, userID, day)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return c, nil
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
	backdated := day.Before(today)
	if backdated && !canBackdate(club, day, u.cfg.Location) {
		return nil, false, ErrCheckInBackdateEarly
	}
	var file *models.File
	if in.FileID != "" {
		file, err = u.files.FindUnused(ctx, in.FileID, userID, models.FilePurposeCheckIn)
		if errors.Is(err, repository.ErrNotFound) {
			// A retry after a lost response sends a file that is now in use:
			// answer with the check-in it belongs to, like any repeat (E1).
			if existing, ok := u.existingWithFile(ctx, club.Club.ID, userID, day, in.FileID); ok {
				return existing, false, nil
			}
			return nil, false, ErrCheckInFileInvalid
		}
		if err != nil {
			return nil, false, apperror.Internal(err)
		}
	}
	row := &models.CheckIn{
		PublicID: utils.NewPublicID(), ClubID: club.Club.ID, UserID: userID,
		CheckDate: day, Message: message, IsBackdated: backdated, CreatedAt: now,
	}
	if file != nil {
		row.FileID = &file.ID
	}
	var c *models.CheckIn
	var created bool
	err = u.stream.Record(ctx, club.Club.ID, func(ctx context.Context) (*StreamChange, error) {
		if err := u.stillMember(ctx, club.Club.ID, userID); err != nil {
			return nil, err
		}
		var err error
		if c, created, err = u.checkIns.CreateOnce(ctx, row); err != nil || !created {
			return nil, err
		}
		// The feed item, backdated or not (US-9.1 AC1, US-6.2 AC3).
		a := &models.Activity{ClubID: c.ClubID, ActorID: c.UserID, Type: models.ActivityCheckIn, CheckInID: &c.ID, CreatedAt: c.CreatedAt}
		if err := u.activities.Create(ctx, a); err != nil {
			return nil, err
		}
		return checkInChange(models.StreamCheckInCreated, c, a.ID), nil
	})
	if errors.Is(err, repository.ErrDuplicate) || // the file was attached elsewhere meanwhile
		errors.Is(err, repository.ErrFileGone) { // or swept as an unused upload (task 032)
		return nil, false, ErrCheckInFileInvalid
	}
	if errors.Is(err, repository.ErrClubGone) { // deleted by the owner a moment ago
		return nil, false, ErrClubNotFound
	}
	if err != nil {
		return nil, false, mapStreamErr(err)
	}
	if !created && file != nil {
		// BR-C1: the day's first check-in stays as it was; the new photo is unused.
		u.discardFile(ctx, file)
	}
	return c, created, nil
}

// existingWithFile is the member's check-in on day if it uses file publicID.
func (u *checkInUsecase) existingWithFile(ctx context.Context, clubID, userID uint, day time.Time, publicID string) (*models.CheckIn, bool) {
	c, err := u.checkIns.FindOnDate(ctx, clubID, userID, day)
	if err != nil || c.FileID == nil {
		return nil, false
	}
	f, err := u.files.FindByID(ctx, *c.FileID)
	if err != nil || f.PublicID != publicID {
		return nil, false
	}
	return c, true
}

// discardFile drops the unused upload; its object is deleted by the storage
// cleanup worker (task 032). If this fails the sweep job removes it later.
func (u *checkInUsecase) discardFile(ctx context.Context, f *models.File) {
	if err := u.files.DeleteUnused(ctx, f, u.clock.Now()); err != nil {
		u.log.Warn("unused file row", zap.Uint("id", f.ID), zap.Error(err))
	}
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
	err = u.stream.Record(ctx, c.ClubID, func(ctx context.Context) (*StreamChange, error) {
		if err := u.stillMember(ctx, c.ClubID, userID); err != nil {
			return nil, err
		}
		if err := u.checkIns.UpdateMessage(ctx, c.ID, msg, now); err != nil {
			return nil, err
		}
		// Same feed item, no new one (US-6.1 AC1.4).
		activityID, err := u.checkInActivityID(ctx, c.ID)
		if err != nil {
			return nil, err
		}
		return checkInChange(models.StreamCheckInUpdated, c, activityID), nil
	})
	if err != nil {
		return nil, mapStreamErr(err)
	}
	c.Message, c.EditedAt = msg, &now
	return c, nil
}

func (u *checkInUsecase) Cancel(ctx context.Context, userID uint, clubPublicID, checkInPublicID string) error {
	c, err := u.ownCheckIn(ctx, userID, clubPublicID, checkInPublicID)
	if err != nil {
		return err
	}
	// BR-C4 [C #32]: today's, or any of yesterday's until the end of today.
	today := utils.Today(u.clock, u.cfg.Location)
	day := c.CheckDate.Format(dateLayout)
	if day != today.Format(dateLayout) && day != today.AddDate(0, 0, -1).Format(dateLayout) {
		return ErrCheckInCancelClosed
	}
	// The photo object is queued in the same transaction (task 032), and so
	// are the stream event (task 020) and removing the feed item, which leaves
	// no trace of the cancel (task 021, US-6.3 AC2).
	err = u.stream.Record(ctx, c.ClubID, func(ctx context.Context) (*StreamChange, error) {
		if err := u.stillMember(ctx, c.ClubID, userID); err != nil {
			return nil, err
		}
		activityID, err := u.activities.DeleteForCheckIn(ctx, c.ID)
		if errors.Is(err, repository.ErrNotFound) {
			activityID, err = 0, nil
		}
		if err != nil {
			return nil, err
		}
		if err := u.checkIns.Delete(ctx, c, u.clock.Now()); err != nil {
			return nil, err
		}
		return checkInChange(models.StreamCheckInDeleted, c, activityID), nil
	})
	if err != nil {
		return mapStreamErr(err)
	}
	return nil
}

func (u *checkInUsecase) PhotoURL(ctx context.Context, userID uint, clubPublicID, checkInPublicID string) (string, error) {
	club, err := u.memberClub(ctx, userID, clubPublicID)
	if err != nil {
		return "", err
	}
	c, err := u.checkIns.FindInClub(ctx, club.Club.ID, checkInPublicID)
	if errors.Is(err, repository.ErrNotFound) {
		return "", ErrPhotoNotFound
	}
	if err != nil {
		return "", apperror.Internal(err)
	}
	if c.FileID == nil {
		return "", ErrPhotoNotFound
	}
	f, err := u.files.FindByID(ctx, *c.FileID)
	if err != nil {
		return "", apperror.Internal(err)
	}
	url, err := u.storage.PresignGet(ctx, f.StorageKey, CheckInPhotoURLTTL)
	if err != nil {
		return "", apperror.Internal(err)
	}
	return url, nil
}

// checkInDay parses the day the member started checking in ("" = today): today
// or yesterday (BR-C3, E19).
func (u *checkInUsecase) checkInDay(date string, today time.Time) (time.Time, error) {
	if date == "" {
		return today, nil
	}
	day, err := time.ParseInLocation(dateLayout, date, u.cfg.Location)
	if err != nil || (!day.Equal(today) && !day.Equal(today.AddDate(0, 0, -1))) {
		return time.Time{}, ErrCheckInDateInvalid
	}
	return day, nil
}

// canBackdate is US-6.2 AC2: day is not before the club's start date nor before
// the member's latest join. Days are compared as "2006-01-02" strings: the
// start date is a DATE column (UTC midnight from Postgres), the join an instant.
func canBackdate(club *composeModel.ClubSummary, day time.Time, loc *time.Location) bool {
	if club.JoinedAt.IsZero() { // not loaded (only FindForMember sets it): never allow
		return false
	}
	d := day.Format(dateLayout)
	return d >= club.Club.StartDate.Format(dateLayout) && d >= utils.DateIn(club.JoinedAt, loc).Format(dateLayout)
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
