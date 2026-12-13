package usecase

import (
	"context"
	"errors"
	"time"

	"go.uber.org/zap"

	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/models"
	apperror "tiny-habit-club/api/shared/error"
	"tiny-habit-club/api/shared/utils"
	"tiny-habit-club/api/third-party/storage"
)

var (
	ErrAvatarType       = apperror.BadRequest("AVATAR_TYPE", "รับเฉพาะไฟล์ JPG, PNG และ WebP")
	ErrAvatarTooLarge   = apperror.BadRequest("AVATAR_TOO_LARGE", "ไฟล์ต้องมีขนาดไม่เกิน 2 MB")
	ErrAvatarDimensions = apperror.BadRequest("AVATAR_DIMENSIONS", "รูปละเอียดเกินไป (เกิน 50 ล้านพิกเซล) กรุณาย่อรูปก่อน")
	ErrAvatarRateLimit  = apperror.TooManyRequests("AVATAR_RATE_LIMIT", "อัปโหลดรูปโปรไฟล์ได้ไม่เกิน 10 ครั้งต่อชั่วโมง")
)

const (
	rateActionAvatarUpload = "avatar_upload"
	avatarUploadsPerHour   = 10 // BR-L
	// AvatarURLTTL: presigned URLs are short-lived so a leaked link stops working (ADR 0001).
	AvatarURLTTL = 15 * time.Minute
)

type profileUsecase struct {
	users   repository.UserRepository
	limits  repository.RateLimitRepository
	storage storage.Storage
	clock   utils.Clock
	log     *zap.Logger
}

// NewProfileUsecase returns the ProfileUsecase.
func NewProfileUsecase(users repository.UserRepository, limits repository.RateLimitRepository, st storage.Storage, clock utils.Clock, log *zap.Logger) ProfileUsecase {
	return &profileUsecase{users: users, limits: limits, storage: st, clock: clock, log: log}
}

func (u *profileUsecase) UpdateDisplayName(ctx context.Context, userID uint, name string) (*models.User, error) {
	name, err := NormalizeDisplayName(name)
	if err != nil {
		return nil, err
	}
	if err := u.users.UpdateDisplayName(ctx, userID, name, u.clock.Now()); err != nil {
		return nil, apperror.Internal(err)
	}
	return u.reload(ctx, userID)
}

// SetAvatar order matters for "all or nothing": store the new object, then
// point the user at it, and only then delete the old object. If the DB update
// fails the new object is removed, so no half-finished upload remains.
func (u *profileUsecase) SetAvatar(ctx context.Context, userID uint, data []byte) (*models.User, error) {
	now := u.clock.Now()
	n, err := u.limits.CountSince(ctx, userID, rateActionAvatarUpload, now.Add(-time.Hour))
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if n >= avatarUploadsPerHour {
		return nil, ErrAvatarRateLimit
	}
	if err := u.limits.Record(ctx, userID, rateActionAvatarUpload, now); err != nil {
		return nil, apperror.Internal(err)
	}

	img, err := utils.ProcessAvatar(data)
	switch {
	case errors.Is(err, utils.ErrImageTooLarge):
		return nil, ErrAvatarTooLarge
	case errors.Is(err, utils.ErrImageType):
		return nil, ErrAvatarType
	case errors.Is(err, utils.ErrImageDimensions):
		return nil, ErrAvatarDimensions
	case err != nil:
		return nil, apperror.Internal(err)
	}

	user, err := u.reload(ctx, userID)
	if err != nil {
		return nil, err
	}
	key := "avatars/" + user.PublicID + "/" + utils.NewPublicID() + ".jpg"
	if err := u.storage.Put(ctx, key, img.Data, img.ContentType); err != nil {
		return nil, apperror.Internal(err)
	}
	if err := u.users.SetAvatarKey(ctx, userID, &key, now); err != nil {
		u.deleteQuietly(ctx, key)
		return nil, apperror.Internal(err)
	}
	if user.AvatarKey != nil {
		u.deleteQuietly(ctx, *user.AvatarKey)
	}
	return u.reload(ctx, userID)
}

func (u *profileUsecase) RemoveAvatar(ctx context.Context, userID uint) (*models.User, error) {
	user, err := u.reload(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user.AvatarKey == nil {
		return user, nil
	}
	old := *user.AvatarKey
	if err := u.users.SetAvatarKey(ctx, userID, nil, u.clock.Now()); err != nil {
		return nil, apperror.Internal(err)
	}
	u.deleteQuietly(ctx, old)
	return u.reload(ctx, userID)
}

func (u *profileUsecase) AvatarURL(ctx context.Context, user *models.User) (*string, error) {
	if user.AvatarKey == nil {
		return nil, nil
	}
	url, err := u.storage.PresignGet(ctx, *user.AvatarKey, AvatarURLTTL)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return &url, nil
}

func (u *profileUsecase) reload(ctx context.Context, userID uint) (*models.User, error) {
	user, err := u.users.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrUnauthenticated
		}
		return nil, apperror.Internal(err)
	}
	return user, nil
}

// deleteQuietly removes an object we no longer need. A failure only leaves an
// orphan object (cleanup job later), so it is logged, not returned.
func (u *profileUsecase) deleteQuietly(ctx context.Context, key string) {
	if err := u.storage.Delete(ctx, key); err != nil {
		u.log.Warn("orphan storage object", zap.String("key", key), zap.Error(err))
	}
}
