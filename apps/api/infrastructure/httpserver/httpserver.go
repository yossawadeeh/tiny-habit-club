// Package httpserver builds banana's engine with shared middleware and runs it
// inside the fx lifecycle (engine/base + plugin-logger, -cors, -maintenance,
// -graceful, -docs; ADR 0003).
package httpserver

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/internal/engine"
)

// NewLogger returns the app logger (engine/plugin-logger, zap).
func NewLogger(cfg *config.Config) (*zap.Logger, error) {
	return engine.NewLogger(cfg.AppEnv == "production")
}

// NewEngine creates the engine with shared middleware.
func NewEngine(cfg *config.Config, log *zap.Logger) *engine.Engine {
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	e := engine.New()
	e.Engine.Use(gin.Recovery())
	e.UseDefaultErrors()
	e.Use(engine.RequestLogger(log))
	if len(cfg.CORSOrigins) > 0 {
		cors := engine.DefaultCORSConfig()
		cors.AllowOrigins = cfg.CORSOrigins
		cors.AllowCredentials = true // auth is an httpOnly cookie
		e.Use(engine.CORS(cors))
	}
	e.Use(engine.Maintenance(func() bool { return engine.IsMaintenanceMode(cfg.Mode) }))
	return e
}

// RegisterDocs serves the OpenAPI spec built from route.Doc(...) with Scalar
// and Swagger UI under /docs (engine/plugin-docs).
func RegisterDocs(cfg *config.Config, e *engine.Engine) {
	if !cfg.DocsEnabled {
		return
	}
	info := engine.DocsInfo{Title: "Tiny Habit Club API", Version: "0.1.0", Description: "Backend for Tiny Habit Club (MVP)."}
	e.Scalar(info)
	e.Swagger(info)
}

// Start runs the server for the fx app's lifetime with graceful shutdown.
func Start(lc fx.Lifecycle, cfg *config.Config, e *engine.Engine, log *zap.Logger) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go func() {
				defer close(done)
				err := e.Serve(ctx, engine.ServerConfig{
					Addr: fmt.Sprintf(":%d", cfg.HTTPPort),
					// 10 MB photo uploads on slow mobile networks: 60 s keeps the same
					// ~1.4 Mbps minimum speed as 5 MB in 30 s (task 071).
					ReadTimeout: 60 * time.Second,
					// Negative = no write timeout: SSE and WebSocket stay open (PRD 12).
					WriteTimeout: -1,
				})
				if err != nil && !errors.Is(err, http.ErrServerClosed) {
					log.Error("http server stopped", zap.Error(err))
				}
			}()
			log.Info("http server starting", zap.Int("port", cfg.HTTPPort))
			return nil
		},
		OnStop: func(stopCtx context.Context) error {
			cancel()
			select {
			case <-done:
				return nil
			case <-stopCtx.Done():
				return stopCtx.Err()
			}
		},
	})
}
