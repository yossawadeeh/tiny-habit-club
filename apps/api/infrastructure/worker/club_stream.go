package worker

import (
	"context"

	"go.uber.org/fx"

	"tiny-habit-club/api/internal/usecase"
	"tiny-habit-club/api/shared/events"
)

// StartClubStream deletes stream events older than 24 hours every hour
// (task 020). On stop it first ends every open stream: SSE connections never
// go idle, so the server's graceful shutdown would otherwise wait them out.
// Invoke it after httpserver.Start: fx stops in reverse order.
func StartClubStream(lc fx.Lifecycle, uc usecase.ClubStreamUsecase, hub *events.ClubStreamHub) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go func() {
				defer close(done)
				uc.RunCleanup(ctx)
			}()
			return nil
		},
		OnStop: func(stopCtx context.Context) error {
			hub.CloseAll()
			cancel()
			select {
			case <-done:
			case <-stopCtx.Done():
			}
			return nil
		},
	})
}
