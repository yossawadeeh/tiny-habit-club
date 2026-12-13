package usecase

import "time"

// CalendarUsecase tells clients what day it is on the server (BR-T), so no
// screen has to trust the device clock.
type CalendarUsecase interface {
	// Today is today's date (midnight) in the server's timezone.
	Today() time.Time
}
