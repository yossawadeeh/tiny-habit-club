package usecase_test

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"

	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/models"
	apperror "tiny-habit-club/api/shared/error"
	"tiny-habit-club/api/shared/utils"
)

type profileEnv struct {
	uc      usecase.ProfileUsecase
	users   *fakeUsers
	storage *fakeStorage
	clock   *utils.FixedClock
	user    *models.User
}

func newProfileEnv(t *testing.T) *profileEnv {
	t.Helper()
	e := &profileEnv{users: newFakeUsers(), storage: newFakeStorage(), clock: &utils.FixedClock{T: time.Date(2026, 11, 25, 7, 0, 0, 0, time.UTC)}}
	e.uc = usecase.NewProfileUsecase(e.users, newFakeRateLimits(), e.storage, e.clock, zap.NewNop())
	e.user = &models.User{PublicID: "01USERPUBLIC", Email: "mind@x.com", DisplayName: "มายด์"}
	if err := e.users.Create(context.Background(), e.user); err != nil {
		t.Fatal(err)
	}
	return e
}

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestUpdateDisplayNameTrimsAndValidates(t *testing.T) {
	e := newProfileEnv(t)
	ctx := context.Background()
	u, err := e.uc.UpdateDisplayName(ctx, e.user.ID, "  แฟน 💕  ")
	if err != nil || u.DisplayName != "แฟน 💕" {
		t.Fatalf("got %+v %v", u, err)
	}
	_, err = e.uc.UpdateDisplayName(ctx, e.user.ID, strings.Repeat("ก", 31))
	wantCode(t, err, "DISPLAY_NAME_LENGTH")
}

func TestSetAvatarStoresProcessedImageAndReplacesTheOldOne(t *testing.T) {
	e := newProfileEnv(t)
	ctx := context.Background()

	u1, err := e.uc.SetAvatar(ctx, e.user.ID, pngBytes(t, 600, 400))
	if err != nil {
		t.Fatal(err)
	}
	if u1.AvatarKey == nil || !strings.HasPrefix(*u1.AvatarKey, "avatars/01USERPUBLIC/") {
		t.Fatalf("avatar key = %v", u1.AvatarKey)
	}
	first := *u1.AvatarKey

	e.clock.Advance(time.Minute)
	u2, err := e.uc.SetAvatar(ctx, e.user.ID, pngBytes(t, 100, 100))
	if err != nil {
		t.Fatal(err)
	}
	if q := e.users.outbox.queued(); len(q) != 1 || q[0] != first {
		t.Fatalf("queued = %v, want the old avatar %s", q, first)
	}
	runCleanup(t, e.users.outbox, e.storage)
	if keys := e.storage.keys(); len(keys) != 1 || keys[0] != *u2.AvatarKey || keys[0] == first {
		t.Fatalf("storage keys = %v, want only the new avatar (F2 AC7)", keys)
	}
}

func TestSetAvatarRejectsBadFiles(t *testing.T) {
	e := newProfileEnv(t)
	_, err := e.uc.SetAvatar(context.Background(), e.user.ID, []byte("not an image"))
	wantCode(t, err, "AVATAR_TYPE")
	big := append(pngBytes(t, 10, 10), make([]byte, utils.MaxImageBytes)...)
	_, err = e.uc.SetAvatar(context.Background(), e.user.ID, big)
	wantCode(t, err, "AVATAR_TOO_LARGE")
	if ae, _ := apperror.As(err); ae.Message != "ไฟล์ต้องมีขนาดไม่เกิน 10 MB" {
		t.Fatalf("message = %q, want the 10 MB message ([C #71])", ae.Message)
	}
	if len(e.storage.keys()) != 0 {
		t.Fatal("rejected files must not be stored")
	}
}

func TestSetAvatarCleansUpWhenSavingToDatabaseFails(t *testing.T) {
	e := newProfileEnv(t)
	ctx := context.Background()
	if _, err := e.uc.SetAvatar(ctx, e.user.ID, pngBytes(t, 50, 50)); err != nil {
		t.Fatal(err)
	}
	before := e.storage.keys()

	e.users.failSetAvatar = true
	if _, err := e.uc.SetAvatar(ctx, e.user.ID, pngBytes(t, 60, 60)); err == nil {
		t.Fatal("expected error when DB update fails")
	}
	after := e.storage.keys()
	if len(after) != 1 || after[0] != before[0] {
		t.Fatalf("storage = %v, want the old avatar kept and the new upload removed", after)
	}
}

func TestSetAvatarAllowsTenUploadsPerHour(t *testing.T) {
	e := newProfileEnv(t)
	ctx := context.Background()
	img := pngBytes(t, 20, 20)
	for i := 0; i < 10; i++ {
		if _, err := e.uc.SetAvatar(ctx, e.user.ID, img); err != nil {
			t.Fatalf("upload %d: %v", i+1, err)
		}
		e.clock.Advance(time.Minute)
	}
	_, err := e.uc.SetAvatar(ctx, e.user.ID, img)
	wantCode(t, err, "AVATAR_RATE_LIMIT")

	e.clock.Advance(51 * time.Minute) // first upload is now more than an hour ago
	if _, err := e.uc.SetAvatar(ctx, e.user.ID, img); err != nil {
		t.Fatalf("after an hour: %v", err)
	}
}

func TestRemoveAvatarDeletesTheFile(t *testing.T) {
	e := newProfileEnv(t)
	ctx := context.Background()
	if _, err := e.uc.SetAvatar(ctx, e.user.ID, pngBytes(t, 50, 50)); err != nil {
		t.Fatal(err)
	}
	u, err := e.uc.RemoveAvatar(ctx, e.user.ID)
	if err != nil || u.AvatarKey != nil {
		t.Fatalf("got %+v %v", u, err)
	}
	runCleanup(t, e.users.outbox, e.storage)
	if len(e.storage.keys()) != 0 {
		t.Fatal("old avatar file must be deleted (F2 AC7)")
	}
	if _, err := e.uc.RemoveAvatar(ctx, e.user.ID); err != nil {
		t.Fatalf("removing again must be fine: %v", err)
	}
}

func TestAvatarURLIsShortLivedOrNil(t *testing.T) {
	e := newProfileEnv(t)
	ctx := context.Background()
	if url, err := e.uc.AvatarURL(ctx, e.user); err != nil || url != nil {
		t.Fatalf("no avatar: got %v %v, want nil", url, err)
	}
	u, err := e.uc.SetAvatar(ctx, e.user.ID, pngBytes(t, 50, 50))
	if err != nil {
		t.Fatal(err)
	}
	url, err := e.uc.AvatarURL(ctx, u)
	if err != nil || url == nil || !strings.Contains(*url, "ttl=15m0s") {
		t.Fatalf("url = %v %v, want 15-minute presigned URL", url, err)
	}
}
