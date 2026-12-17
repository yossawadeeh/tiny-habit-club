// Package worker runs background jobs inside the API process.
package worker

import (
	"context"

	"go.uber.org/fx"

	"tiny-habit-club/api/internal/usecase"
)

// StartStorageCleanup runs the storage cleanup worker for the life of the
// app (task 032). On stop it takes no new work; a batch cut short stays in
// the outbox and is picked up again after the restart.
func StartStorageCleanup(lc fx.Lifecycle, uc usecase.StorageCleanupUsecase) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go func() {
				defer close(done)
				uc.Run(ctx)
			}()
			return nil
		},
		OnStop: func(stopCtx context.Context) error {
			cancel()
			select {
			case <-done:
			case <-stopCtx.Done():
			}
			return nil
		},
	})
}
