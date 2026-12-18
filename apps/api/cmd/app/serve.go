package main

import (
	"github.com/spf13/cobra"
	"go.uber.org/fx"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/infrastructure/database"
	"tiny-habit-club/api/infrastructure/httpserver"
	"tiny-habit-club/api/infrastructure/token"
	"tiny-habit-club/api/infrastructure/worker"
	"tiny-habit-club/api/internal/handler"
	"tiny-habit-club/api/internal/repository"
	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/routers"
	"tiny-habit-club/api/shared/events"
	"tiny-habit-club/api/shared/middlewares"
	"tiny-habit-club/api/shared/utils"
	"tiny-habit-club/api/third-party/storage"
)

func newServeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Run the HTTP server",
		Run: func(*cobra.Command, []string) {
			fx.New(
				fx.Provide(
					// infrastructure
					config.NewConfig,
					database.NewDB,
					httpserver.NewLogger,
					httpserver.NewEngine,
					token.NewTokenIssuer,
					utils.NewSystemClock,
					events.NewSessionRevocations,
					events.NewClubAccess,
					events.NewClubStreamHub,
					events.NewClubSocketHub,
					repository.NewTransactor,
					// repositories
					repository.NewHealthRepository,
					repository.NewUserRepository,
					repository.NewSessionRepository,
					repository.NewLoginAttemptRepository,
					repository.NewRateLimitRepository,
					repository.NewClubRepository,
					repository.NewCheckInRepository,
					repository.NewFileRepository,
					repository.NewProgressRepository,
					repository.NewMembershipRepository,
					repository.NewStorageDeletionRepository,
					repository.NewClubStreamEventRepository,
					repository.NewActivityRepository,
					repository.NewReactionRepository,
					repository.NewChatRepository,
					repository.NewPresenceRepository,
					// third-party
					storage.NewS3Storage,
					// usecases
					usecase.NewHealthUsecase,
					usecase.NewAuthUsecase,
					usecase.NewProfileUsecase,
					usecase.NewClubUsecase,
					usecase.NewCheckInUsecase,
					usecase.NewFileUsecase,
					usecase.NewCalendarUsecase,
					usecase.NewProgressUsecase,
					usecase.NewMembershipUsecase,
					usecase.NewStorageCleanupUsecase,
					usecase.NewClubEventLog,
					usecase.NewClubStreamUsecase,
					usecase.NewClubSocketUsecase,
					usecase.NewActivityUsecase,
					usecase.NewReactionUsecase,
					usecase.NewChatUsecase,
					func(u usecase.AuthUsecase) usecase.SessionChecker { return u },
					// middleware
					func(u usecase.AuthUsecase) middlewares.Authenticator { return u },
					middlewares.NewRequireAuth,
					middlewares.NewOptionalAuth,
					// handlers
					handler.NewHealthHandler,
					handler.NewAuthHandler,
					handler.NewProfileHandler,
					handler.NewClubHandler,
					handler.NewCheckInHandler,
					handler.NewFileHandler,
					handler.NewCalendarHandler,
					handler.NewProgressHandler,
					handler.NewMembershipHandler,
					handler.NewClubStreamHandler,
					handler.NewClubSocketHandler,
					handler.NewActivityHandler,
					handler.NewReactionHandler,
					handler.NewChatHandler,
				),
				fx.Invoke(

					routers.RegisterHealthRoutes,
					routers.RegisterAuthRoutes,
					routers.RegisterProfileRoutes,
					routers.RegisterClubRoutes,
					routers.RegisterCheckInRoutes,
					routers.RegisterFileRoutes,
					routers.RegisterCalendarRoutes,
					routers.RegisterProgressRoutes,
					routers.RegisterMembershipRoutes,
					routers.RegisterClubStreamRoutes,
					routers.RegisterClubSocketRoutes,
					routers.RegisterActivityRoutes,
					routers.RegisterReactionRoutes,
					routers.RegisterChatRoutes,
					httpserver.RegisterDocs, // after all routes so the spec includes them
					httpserver.Start,
					worker.StartStorageCleanup,
					worker.StartClubStream, // after httpserver.Start: its stop ends the streams first
					worker.StartClubSocket, // likewise for the WebSockets
				),
			).Run()
		},
	}
}
