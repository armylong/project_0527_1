package utils

import (
	"testing"
	"time"
	"pollution-api/src/internal/utils"
)

func TestTimeToDateString(t *testing.T) {
	testTime := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)
	result := utils.TimeToDateString(testTime)
	expected := "2024-01-15"
	if result != expected {
		t.Errorf("Expected %s, got %s", expected, result)
	}
}

func TestDateStringToTime(t *testing.T) {
	dateStr := "2024-01-15"
	result, err := utils.DateStringToTime(dateStr)
	if err != nil {
		t.Errorf("Failed to parse date: %v", err)
	}
	expected := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)
	if !result.Equal(expected) {
		t.Errorf("Expected %v, got %v", expected, result)
	}
}

func TestDaysBetween(t *testing.T) {
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)
	result := utils.DaysBetween(start, end)
	expected := 14
	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}
}

func TestHoursBetween(t *testing.T) {
	start := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)
	end := time.Date(2024, 1, 1, 14, 30, 0, 0, time.UTC)
	result := utils.HoursBetween(start, end)
	expected := 4.5
	if result != expected {
		t.Errorf("Expected %f, got %f", expected, result)
	}
}
