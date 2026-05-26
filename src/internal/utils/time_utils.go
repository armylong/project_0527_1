package utils

import "time"

func TimeToDateString(t time.Time) string {
	return t.Format("2006-01-02")
}

func TimeToDateTimeString(t time.Time) string {
	return t.Format("2006-01-02T15:04:05Z")
}

func DateStringToTime(s string) (time.Time, error) {
	return time.Parse("2006-01-02", s)
}

func DateTimeStringToTime(s string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	return time.Parse("2006-01-02T15:04:05Z", s)
}

func DaysBetween(start, end time.Time) int {
	return int(end.Sub(start).Hours() / 24)
}

func HoursBetween(start, end time.Time) float64 {
	return end.Sub(start).Hours()
}
