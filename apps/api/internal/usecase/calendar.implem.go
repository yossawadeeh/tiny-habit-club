package usecase

import (
	"time"

	"tiny-habit-club/api/infrastructure/config"
	"tiny-habit-club/api/shared/utils"
)

type calendarUsecase struct {
	cfg   *config.Config
	clock utils.Clock
}

// NewCalendarUsecase returns the CalendarUsecase.
func NewCalendarUsecase(cfg *config.Config, clock utils.Clock) CalendarUsecase {
	return &calendarUsecase{cfg: cfg, clock: clock}
}

func (u *calendarUsecase) Today() time.Time { return utils.Today(u.clock, u.cfg.Location) }
