package usecase_test

import (
	"bytes"
	"context"
	"image/jpeg"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"

	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/models"
	apperror "tiny-habit-club/api/shared/error"
	"tiny-habit-club/api/shared/utils"
)

func (e *checkInEnv) upload(t *testing.T, userID uint) string {
	t.Helper()
	f, err := e.fileUC.Upload(context.Background(), userID, models.FilePurposeCheckIn, pngBytes(t, 40, 30))
	if err != nil {
		t.Fatal(err)
	}
	return f.PublicID
}

// leave marks userID as having left every club (E20).
func (f *fakeClubs) leave(userID uint) {
	f.mu.Lock()
	defer f.mu.Unlock()
	now := time.Now()
	for _, m := range f.members {
		if m.UserID == userID {
			m.LeftAt = &now
		}
	}
}

func TestUploadCheckInPhotoStoresAProcessedJPEG(t *testing.T) {
	e := newCheckInEnv(t)
	f, err := e.fileUC.Upload(context.Background(), 7, models.FilePurposeCheckIn, pngBytes(t, 2000, 1000))
	if err != nil {
		t.Fatal(err)
	}
	if len(f.PublicID) != 26 || f.OwnerID != 7 || f.Purpose != "checkin" || f.ContentType != "image/jpeg" {
		t.Fatalf("file = %+v", f)
	}
	if f.Width != 1280 || f.Height != 640 || !strings.HasPrefix(f.StorageKey, "checkins/") {
		t.Fatalf("size %dx%d key %q, want 1280x640 under checkins/", f.Width, f.Height, f.StorageKey)
	}
	stored, ok := e.storage.objects[f.StorageKey]
	if !ok || len(stored) != f.SizeBytes {
		t.Fatalf("object missing or size mismatch")
	}
	if _, err := jpeg.DecodeConfig(bytes.NewReader(stored)); err != nil {
		t.Fatalf("stored object is not a JPEG: %v", err)
	}
}

func TestUploadRejectsBadFiles(t *testing.T) {
	e := newCheckInEnv(t)
	ctx := context.Background()
	_, err := e.fileUC.Upload(ctx, 7, models.FilePurposeCheckIn, []byte("definitely not a jpeg"))
	wantCode(t, err, "PHOTO_TYPE")
	_, err = e.fileUC.Upload(ctx, 7, models.FilePurposeCheckIn, make([]byte, utils.MaxImageBytes+1))
	wantCode(t, err, "PHOTO_TOO_LARGE")
	if ae, _ := apperror.As(err); ae.Message != "ไฟล์ต้องมีขนาดไม่เกิน 10 MB" {
		t.Fatalf("message = %q, want the 10 MB message ([C #71])", ae.Message)
	}
	_, err = e.fileUC.Upload(ctx, 7, "avatar", pngBytes(t, 10, 10))
	wantCode(t, err, "FILE_PURPOSE_INVALID")
	if len(e.storage.keys()) != 0 || e.files.count() != 0 {
		t.Fatal("rejected uploads must leave nothing behind")
	}
}

func TestUploadCleansUpWhenSavingToDatabaseFails(t *testing.T) {
	e := newCheckInEnv(t)
	e.files.failCreate = true
	if _, err := e.fileUC.Upload(context.Background(), 7, models.FilePurposeCheckIn, pngBytes(t, 40, 30)); err == nil {
		t.Fatal("expected an error when the files row can't be saved")
	}
	if keys := e.storage.keys(); len(keys) != 0 {
		t.Fatalf("storage = %v, want the uploaded object removed", keys)
	}
}

// BR-L: 30 per person per Bangkok day, retries and rejected files included.
func TestUploadAllowsThirtyPerBangkokDay(t *testing.T) {
	e := newCheckInEnv(t) // 23:30 Bangkok on the 25th
	ctx := context.Background()
	if _, err := e.fileUC.Upload(ctx, 7, models.FilePurposeCheckIn, []byte("bad")); err == nil {
		t.Fatal("bad file should fail")
	}
	for i := 2; i <= 30; i++ {
		e.clock.Advance(10 * time.Second)
		if _, err := e.fileUC.Upload(ctx, 7, models.FilePurposeCheckIn, pngBytes(t, 8, 8)); err != nil {
			t.Fatalf("upload %d: %v", i, err)
		}
	}
	_, err := e.fileUC.Upload(ctx, 7, models.FilePurposeCheckIn, pngBytes(t, 8, 8))
	wantCode(t, err, "PHOTO_RATE_LIMIT")
	if _, err := e.fileUC.Upload(ctx, 8, models.FilePurposeCheckIn, pngBytes(t, 8, 8)); err != nil {
		t.Fatalf("another person has their own limit: %v", err)
	}

	e.clock.T = time.Date(2026, 11, 25, 17, 0, 1, 0, time.UTC) // 00:00:01 on the 26th in Bangkok
	if _, err := e.fileUC.Upload(ctx, 7, models.FilePurposeCheckIn, pngBytes(t, 8, 8)); err != nil {
		t.Fatalf("a new Bangkok day: %v", err)
	}
}

func TestCheckInWithPhoto(t *testing.T) {
	e := newCheckInEnv(t)
	fileID := e.upload(t, 7)
	c, created, err := e.uc.Create(context.Background(), 7, e.clubID, usecase.CreateCheckInInput{FileID: fileID})
	if err != nil || !created || c.FileID == nil {
		t.Fatalf("created=%v err=%v fileID=%v", created, err, c.FileID)
	}
	url, err := e.uc.PhotoURL(context.Background(), 7, e.clubID, c.PublicID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(url, "checkins/") || !strings.HasSuffix(url, "ttl=1m0s") {
		t.Fatalf("url = %q, want a 60-second presigned URL", url)
	}
}

// US-6.2 AC3.1: a backdated check-in takes a photo like any other.
func TestBackdateWithPhoto(t *testing.T) {
	e := newCheckInEnv(t)
	e.clock.T = time.Date(2026, 11, 26, 2, 0, 0, 0, time.UTC)
	fileID := e.upload(t, 7)
	c, created, err := e.uc.Create(context.Background(), 7, e.clubID, usecase.CreateCheckInInput{Date: "2026-11-25", FileID: fileID})
	if err != nil || !created || c.FileID == nil || !c.IsBackdated {
		t.Fatalf("created=%v err=%v fileID=%v backdated=%v", created, err, c.FileID, c.IsBackdated)
	}
}

func TestCheckInPhotoMustBeMyOwnUnusedFile(t *testing.T) {
	e := newCheckInEnv(t)
	ctx := context.Background()
	e.clubs.addMember(1, 8)

	theirs := e.upload(t, 8)
	_, _, err := e.uc.Create(ctx, 7, e.clubID, usecase.CreateCheckInInput{FileID: theirs})
	wantCode(t, err, "CHECKIN_FILE_INVALID")
	_, _, err = e.uc.Create(ctx, 7, e.clubID, usecase.CreateCheckInInput{FileID: "01UNKNOWN0000000000000000X"})
	wantCode(t, err, "CHECKIN_FILE_INVALID")

	mine := e.upload(t, 7)
	if _, _, err := e.uc.Create(ctx, 7, e.clubID, usecase.CreateCheckInInput{FileID: mine}); err != nil {
		t.Fatal(err)
	}
	other, err := e.clubUC.Create(ctx, 7, validClub())
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = e.uc.Create(ctx, 7, other.Club.PublicID, usecase.CreateCheckInInput{FileID: mine})
	wantCode(t, err, "CHECKIN_FILE_INVALID")
	if e.checkIns.count() != 1 {
		t.Fatalf("rows = %d, want only the first check-in", e.checkIns.count())
	}
}

// BR-C1 + user decision: the first check-in of the day stays as it is; a new
// photo sent with a repeat is thrown away, but a retry with the same file is fine.
func TestCheckInAgainKeepsTheFirstPhoto(t *testing.T) {
	e := newCheckInEnv(t)
	ctx := context.Background()
	first := e.upload(t, 7)
	c, _, err := e.uc.Create(ctx, 7, e.clubID, usecase.CreateCheckInInput{FileID: first})
	if err != nil {
		t.Fatal(err)
	}

	retry, created, err := e.uc.Create(ctx, 7, e.clubID, usecase.CreateCheckInInput{FileID: first})
	if err != nil || created || retry.PublicID != c.PublicID || *retry.FileID != *c.FileID {
		t.Fatalf("retry with the same file: created=%v err=%v", created, err)
	}

	second := e.upload(t, 7)
	again, created, err := e.uc.Create(ctx, 7, e.clubID, usecase.CreateCheckInInput{FileID: second})
	if err != nil || created || again.PublicID != c.PublicID || *again.FileID != *c.FileID {
		t.Fatalf("repeat with a new file: created=%v err=%v", created, err)
	}
	runCleanup(t, e.files.outbox, e.storage)
	if e.files.count() != 1 || len(e.storage.keys()) != 1 {
		t.Fatalf("files=%d objects=%d, want the unused second photo removed", e.files.count(), len(e.storage.keys()))
	}
}

func TestCancelDeletesThePhotoForGood(t *testing.T) {
	e := newCheckInEnv(t)
	c, _, err := e.uc.Create(context.Background(), 7, e.clubID, usecase.CreateCheckInInput{FileID: e.upload(t, 7)})
	if err != nil {
		t.Fatal(err)
	}
	if err := e.uc.Cancel(context.Background(), 7, e.clubID, c.PublicID); err != nil {
		t.Fatal(err)
	}
	if q := e.files.outbox.queued(); e.files.count() != 0 || len(q) != 1 {
		t.Fatalf("files=%d queued=%v, want the row gone and the photo queued in the same step", e.files.count(), q)
	}
	runCleanup(t, e.files.outbox, e.storage)
	if len(e.storage.keys()) != 0 {
		t.Fatalf("objects=%v, want the photo gone after the worker", e.storage.keys())
	}
}

// AC1.6 + E20: every request checks active membership.
func TestPhotoURLOnlyForActiveMembers(t *testing.T) {
	e := newCheckInEnv(t)
	ctx := context.Background()
	e.clubs.addMember(1, 8)
	c, _, err := e.uc.Create(ctx, 7, e.clubID, usecase.CreateCheckInInput{FileID: e.upload(t, 7)})
	if err != nil {
		t.Fatal(err)
	}
	url, err := e.uc.PhotoURL(ctx, 8, e.clubID, c.PublicID)
	if err != nil {
		t.Fatalf("a member sees friends' photos: %v", err)
	}
	// E20 [C #31]: a URL handed out earlier stops working within 60 seconds.
	if !strings.HasSuffix(url, "?ttl=1m0s") {
		t.Fatalf("photo URL = %q, want a presigned URL that lives 60 seconds", url)
	}
	_, err = e.uc.PhotoURL(ctx, 99, e.clubID, c.PublicID)
	wantCode(t, err, "CLUB_NOT_FOUND")
	e.clubs.leave(8)
	_, err = e.uc.PhotoURL(ctx, 8, e.clubID, c.PublicID)
	wantCode(t, err, "CLUB_NOT_FOUND")

	e.clubs.addMember(1, 9)
	noPhoto, _, err := e.uc.Create(ctx, 9, e.clubID, usecase.CreateCheckInInput{})
	if err != nil {
		t.Fatal(err)
	}
	_, err = e.uc.PhotoURL(ctx, 7, e.clubID, noPhoto.PublicID)
	wantCode(t, err, "PHOTO_NOT_FOUND")
}

// sweptFileCheckIns answers like Postgres when the photo's files row was
// swept as an unused upload just before the insert: a file_id foreign-key
// violation (task 032).
type sweptFileCheckIns struct{ *fakeCheckIns }

func (sweptFileCheckIns) CreateOnce(context.Context, *models.CheckIn) (*models.CheckIn, bool, error) {
	return nil, false, repository.ErrFileGone
}

func TestCheckInWithASweptPhotoIsFileInvalidNotA500(t *testing.T) {
	e := newCheckInEnv(t)
	fileID := e.upload(t, 7)
	uc := usecase.NewCheckInUsecase(testConfig(t), e.clubs, sweptFileCheckIns{e.checkIns}, newFakeActivities(e.checkIns, e.clubs), e.files, e.storage, e.clock, zap.NewNop(), noStream(e.clock))
	_, _, err := uc.Create(context.Background(), 7, e.clubID, usecase.CreateCheckInInput{FileID: fileID})
	wantAppError(t, err, usecase.ErrCheckInFileInvalid)
}
