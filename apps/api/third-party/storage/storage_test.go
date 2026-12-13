package storage_test

import (
	"testing"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/third-party/storage"
)

func TestNewS3StorageRequiresBucket(t *testing.T) {
	if _, err := storage.NewS3Storage(&config.Config{}); err == nil {
		t.Fatal("expected error without STORAGE_BUCKET")
	}
}
