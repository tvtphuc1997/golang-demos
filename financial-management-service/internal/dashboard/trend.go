package dashboard

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"financial-management-service/internal/platform/dateutil"
	"financial-management-service/internal/transaction"
)

const (
	PeriodWeek  = "week"
	PeriodMonth = "month"
	PeriodYear  = "year"
)

var bucketUnit = map[string]string{
	PeriodWeek:  "day",
	PeriodMonth: "month",
	PeriodYear:  "year",
}

var bucketCount = map[string]int{
	PeriodMonth: 12,
	PeriodYear:  5,
}

func (s *service) Trend(ctx context.Context, userID bson.ObjectID, month, period string) (*TrendResponse, error) {
	if period == "" {
		period = PeriodMonth
	}
	if month == "" {
		month = dateutil.CurrentMonth()
	}

	anchor, err := trendAnchor(month, time.Now())
	if err != nil {
		return nil, err
	}
	starts := bucketStarts(anchor, period)
	from := starts[0]
	to := addBuckets(starts[len(starts)-1], period, 1)

	totals, err := s.stats.SumByPeriod(ctx, userID, from, to, bucketUnit[period])
	if err != nil {
		return nil, err
	}
	return &TrendResponse{Period: period, Points: toPoints(starts, totals)}, nil
}

func toPoints(starts []time.Time, totals []transaction.PeriodTotal) []TrendPoint {
	points := make([]TrendPoint, len(starts))
	indexByStart := make(map[int64]int, len(starts))
	for i, start := range starts {
		points[i] = TrendPoint{Start: dateutil.FormatDate(start)}
		indexByStart[start.Unix()] = i
	}

	for _, t := range totals {
		i, ok := indexByStart[t.Start.Unix()]
		if !ok {
			continue
		}
		switch t.Type {
		case transaction.TypeIncome:
			points[i].Income += t.Total
		case transaction.TypeExpense:
			points[i].Expense += t.Total
		}
	}
	return points
}

func trendAnchor(month string, now time.Time) (time.Time, error) {
	_, nextMonth, err := dateutil.MonthRange(month)
	if err != nil {
		return time.Time{}, err
	}
	lastDay := nextMonth.AddDate(0, 0, -1)

	y, m, d := now.UTC().Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	if today.Before(lastDay) {
		return today, nil
	}
	return lastDay, nil
}

func bucketStarts(anchor time.Time, period string) []time.Time {
	last := bucketStart(anchor, period)
	count := bucketCount[period]
	if period == PeriodWeek {
		count = daysSinceMonday(last) + 1
	}

	starts := make([]time.Time, count)
	for i := range count {
		starts[i] = addBuckets(last, period, i-(count-1))
	}
	return starts
}

func daysSinceMonday(day time.Time) int {
	return (int(day.Weekday()) + 6) % 7
}

func bucketStart(t time.Time, period string) time.Time {
	y, m, d := t.UTC().Date()
	switch period {
	case PeriodWeek:
		return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	case PeriodYear:
		return time.Date(y, time.January, 1, 0, 0, 0, 0, time.UTC)
	default:
		return time.Date(y, m, 1, 0, 0, 0, 0, time.UTC)
	}
}

func addBuckets(start time.Time, period string, n int) time.Time {
	switch period {
	case PeriodWeek:
		return start.AddDate(0, 0, n)
	case PeriodYear:
		return start.AddDate(n, 0, 0)
	default:
		return start.AddDate(0, n, 0)
	}
}
