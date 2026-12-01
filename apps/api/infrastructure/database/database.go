// Package database opens the Postgres connection and runs migrations.
package database

import (
	"context"
	"errors"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres" // driver
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"go.uber.org/fx"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/migrations"
)

// NewGormDB opens the database. Connection failures at startup are not fatal:
// the app starts and /health reports the problem, so a DB outage is visible
// instead of a crash loop.
func NewGormDB(lc fx.Lifecycle, cfg *config.Config) (*gorm.DB, error) {
	db, err := Open(cfg)
	if err != nil {
		return nil, err
	}
	lc.Append(fx.Hook{OnStop: func(context.Context) error {
		sqlDB, err := db.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}})
	return db, nil
}

// Open creates a *gorm.DB without lifecycle hooks (CLI commands, tests).
func Open(cfg *config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.DB.DSN(cfg.Location.String())), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
		// Don't fail startup when the DB is down; /health reports it instead.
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
