package dateutil

import (
	"time"

	"financial-management-service/internal/platform/apperror"
)

const (
	DateLayout  = "2006-01-02"
	MonthLayout = "2006-01"
)

func ParseDate(value string) (time.Time, error) {
	t, err := time.Parse(DateLayout, value)
	if err != nil {
		return time.Time{}, apperror.Validation("input.date").With("field", "date")
	}
	return t, nil
}

func FormatDate(t time.Time) string {
	return t.UTC().Format(DateLayout)
}

func MonthRange(month string) (from, to time.Time, err error) {
	if month == "" {
		month = CurrentMonth()
	}
	from, err = time.Parse(MonthLayout, month)
	if err != nil {
		return time.Time{}, time.Time{}, apperror.Validation("input.month").With("field", "month")
	}
	return from, from.AddDate(0, 1, 0), nil
}

func CurrentMonth() string {
	return time.Now().UTC().Format(MonthLayout)
}
