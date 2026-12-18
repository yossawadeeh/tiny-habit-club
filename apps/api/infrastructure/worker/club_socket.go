package worker

import (
	"context"

	"go.uber.org/fx"

	"tiny-habit-club/api/internal/usecase"
)

// StartClubSocket ends every club WebSocket on stop (task 039): hijacked
// connections are not tracked by the server's graceful shutdown, so they get
// a "going away" close here first. Invoke it after httpserver.Start: fx stops
// in reverse order.
func StartClubSocket(lc fx.Lifecycle, uc usecase.ClubSocketUsecase) {
	lc.Append(fx.Hook{
		OnStop: func(stopCtx context.Context) error {
			uc.Shutdown(stopCtx)
			return nil
		},
	})
}
