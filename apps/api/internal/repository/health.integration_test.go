//go:build integration

package repository_test

import (
	"context"
	"testing"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/infrastructure/database"
	"tiny-habit-club/api/internal/repository"
)

// Requires `docker compose up -d` (Postgres). Run with: pnpm test:api:integration
func TestHealthRepositoryPingRealDB(t *testing.T) {
	cfg, err := config.NewConfig()
	if err != nil {
		t.Fatal(err)
	}
	db, err := database.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() }) // else every test leaks a pool
	if err := repository.NewHealthRepository(db).Ping(context.Background()); err != nil {
		t.Fatalf("ping real Postgres: %v (is docker compose up?)", err)
	}
}

func TestHealthRepositoryPingUnreachableDB(t *testing.T) {
	cfg, err := config.NewConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg.DB.Port = 1 // nothing listens here
	db, err := database.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() }) // else every test leaks a pool
	if err := repository.NewHealthRepository(db).Ping(context.Background()); err == nil {
		t.Fatal("expected ping error for unreachable DB")
	}
}
