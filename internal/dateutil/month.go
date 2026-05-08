package dateutil

import (
	"fmt"
	"time"
)

const monthLayout = "01-2006"

// ParseMonth parses MM-YYYY string into UTC month start.
func ParseMonth(value string) (time.Time, error) {
	parsed, err := time.Parse(monthLayout, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse month: %w", err)
	}

	return time.Date(parsed.Year(), parsed.Month(), 1, 0, 0, 0, 0, time.UTC), nil
}

// FormatMonth форматирует дату в API-формат MM-YYYY.
func FormatMonth(value time.Time) string {
	return value.UTC().Format(monthLayout)
}
