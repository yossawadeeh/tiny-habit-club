package utils

import "time"

// Goal periods (BR-G1/G2). day must be a calendar day at midnight in the server
// timezone (see DateIn); results are midnights in the same location.
//   daily   — the day itself
//   weekly  — Sunday to Saturday ([C #24])
//   monthly — the 1st to the last day of the month

// PeriodStart returns the first day of the period of goalType containing day.
func PeriodStart(goalType string, day time.Time) time.Time {
	y, m, dd := day.Date()
	loc := day.Location()
	switch goalType {
	case "weekly":
		return time.Date(y, m, dd-int(day.Weekday()), 0, 0, 0, 0, loc)
	case "monthly":
		return time.Date(y, m, 1, 0, 0, 0, 0, loc)
	default:
		return time.Date(y, m, dd, 0, 0, 0, 0, loc)
	}
}

// NextPeriodStart returns the first day of the period after the one containing day.
func NextPeriodStart(goalType string, day time.Time) time.Time {
	start := PeriodStart(goalType, day)
	y, m, dd := start.Date()
	loc := start.Location()
	switch goalType {
	case "weekly":
		return time.Date(y, m, dd+7, 0, 0, 0, 0, loc)
	case "monthly":
		return time.Date(y, m+1, 1, 0, 0, 0, 0, loc)
	default:
		return time.Date(y, m, dd+1, 0, 0, 0, 0, loc)
	}
}
