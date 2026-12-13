package usecase

import (
	"context"
	"errors"
	"time"

	"go.uber.org/zap"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
	apperror "tiny-habit-club/api/shared/error"
	"tiny-habit-club/api/shared/utils"
	"tiny-habit-club/api/third-party/storage"
)

var (
	ErrFilePurposeInvalid = apperror.BadRequest("FILE_PURPOSE_INVALID", "ไม่รองรับไฟล์ประเภทนี้")
	ErrPhotoType          = apperror.BadRequest("PHOTO_TYPE", "รับเฉพาะไฟล์ JPG, PNG และ WebP")
	ErrPhotoTooLarge      = apperror.BadRequest("PHOTO_TOO_LARGE", "ไฟล์ต้องมีขนาดไม่เกิน 5 MB")
	ErrPhotoDimensions    = apperror.BadRequest("PHOTO_DIMENSIONS", "รูปละเอียดเกินไป (เกิน 50 ล้านพิกเซล) กรุณาย่อรูปก่อน")
	ErrPhotoRateLimit     = apperror.TooManyRequests("PHOTO_RATE_LIMIT", "อัปโหลดรูปได้ไม่เกิน 30 ครั้งต่อวัน ลองใหม่พรุ่งนี้")
)

const (
	rateActionCheckInPhoto = "checkin_photo_upload"
	checkInPhotosPerDay    = 30 // BR-L, retries included
)

type fileUsecase struct {
	cfg     *config.Config
	files   repository.FileRepository
	limits  repository.RateLimitRepository
	storage storage.Storage
	clock   utils.Clock
	log     *zap.Logger
}

// NewFileUsecase returns the FileUsecase.
func NewFileUsecase(cfg *config.Config, files repository.FileRepository, limits repository.RateLimitRepository, st storage.Storage, clock utils.Clock, log *zap.Logger) FileUsecase {
	return &fileUsecase{cfg: cfg, files: files, limits: limits, storage: st, clock: clock, log: log}
}

func (u *fileUsecase) Upload(ctx context.Context, userID uint, purpose string, data []byte) (*models.File, error) {
	if purpose != models.FilePurposeCheckIn {
		return nil, ErrFilePurposeInvalid
	}
	now := u.clock.Now()
	// The day is the Bangkok calendar day (BR-T), counted from its midnight.
	dayStart := utils.DateIn(now, u.cfg.Location).Add(-time.Nanosecond)
	// Consumed before the file is checked, so failed tries count too (BR-L).
	ok, err := u.limits.Consume(ctx, userID, rateActionCheckInPhoto, dayStart, checkInPhotosPerDay, now)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if !ok {
		return nil, ErrPhotoRateLimit
	}

	img, err := utils.ProcessCheckInPhoto(data)
	switch {
	case errors.Is(err, utils.ErrImageTooLarge):
		return nil, ErrPhotoTooLarge
	case errors.Is(err, utils.ErrImageType):
		return nil, ErrPhotoType
	case errors.Is(err, utils.ErrImageDimensions):
		return nil, ErrPhotoDimensions
	case err != nil:
		return nil, apperror.Internal(err)
	}

	publicID := utils.NewPublicID()
	f := &models.File{
		PublicID: publicID, OwnerID: userID, Purpose: purpose,
		StorageKey: "checkins/" + publicID + ".jpg", ContentType: img.ContentType,
		SizeBytes: len(img.Data), Width: img.Width, Height: img.Height, CreatedAt: now,
	}
	if err := u.storage.Put(ctx, f.StorageKey, img.Data, img.ContentType); err != nil {
		return nil, apperror.Internal(err)
	}
	if err := u.files.Create(ctx, f); err != nil {
		deleteObjectQuietly(ctx, u.storage, u.log, f.StorageKey)
		return nil, apperror.Internal(err)
	}
	return f, nil
}

// deleteObjectQuietly removes an object we no longer need. A failure only
// leaves an orphan object (cleanup job later), so it is logged, not returned.
func deleteObjectQuietly(ctx context.Context, st storage.Storage, log *zap.Logger, key string) {
	if err := st.Delete(ctx, key); err != nil {
		log.Warn("orphan storage object", zap.String("key", key), zap.Error(err))
	}
}
