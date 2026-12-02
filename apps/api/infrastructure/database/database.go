// Package database opens the Postgres connection and runs migrations.
package database

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres" // driver
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"go.uber.org/fx"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/internal/repo"
	"tiny-habit-club/api/migrations"
)

// NewDB opens the database (banana repo/plugin-postgres). Connection failures
// at startup are not fatal: the app starts and /health reports the problem,
// so a DB outage is visible instead of a crash loop.
func NewDB(lc fx.Lifecycle, cfg *config.Config) (*repo.DB, error) {
	db, err := Open(cfg)
	if err != nil {
		return nil, err
	}
	lc.Append(fx.Hook{OnStop: func(context.Context) error { return db.Close() }})
	return db, nil
}

// Open creates a *repo.DB without lifecycle hooks (CLI commands, tests).
func Open(cfg *config.Config) (*repo.DB, error) {
	db, err := repo.OpenPostgres(repo.PostgresConfig{
		Host:     cfg.DB.Host,
		Port:     strconv.Itoa(cfg.DB.Port),
		User:     cfg.DB.User,
		Password: cfg.DB.Password,
		DBName:   cfg.DB.Name,
		SSLMode:  cfg.DB.SSLMode,
		// TimeZone left empty on purpose: the banana template URL-encodes it
		// ("Asia%2FBangkok"), which Postgres rejects (see issue 011 Notes).
		// The app doesn't rely on the DB session timezone: timestamptz values
		// are absolute instants, and DATE columns are compared with dates
		// already computed in cfg.Location (BR-T).
	}, &gorm.Config{
		Logger:               logger.Default.LogMode(logger.Warn),
		DisableAutomaticPing: true,
	})
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	return db, nil
}

// Migrate applies migrations. direction is "up" or "down" (down = one step).
func Migrate(cfg *config.Config, direction string) error {
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return fmt.Errorf("migration source: %w", err)
	}
	m, err := migrate.NewWithSourceInstance("iofs", src, cfg.DB.URL())
	if err != nil {
		return fmt.Errorf("migration init: %w", err)
	}
	defer m.Close()
	switch direction {
	case "up":
		err = m.Up()
	case "down":
		err = m.Steps(-1)
	default:
		return fmt.Errorf("unknown direction %q (use up or down)", direction)
	}
	if errors.Is(err, migrate.ErrNoChange) {
		return nil
	}
	return err
}
