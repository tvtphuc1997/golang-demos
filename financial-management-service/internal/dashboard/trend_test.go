package dashboard

import (
	"testing"
	"time"

	"financial-management-service/internal/platform/dateutil"
	"financial-management-service/internal/transaction"
)

func date(s string) time.Time {
	t, _ := time.Parse(dateutil.DateLayout, s)
	return t
}

func TestBucketStarts(t *testing.T) {
	tests := []struct {
		period      string
		anchor      string
		first, last string
		count       int
	}{

		{PeriodWeek, "2026-12-08", "2026-09-21", "2026-12-07", 12},
		{PeriodMonth, "2026-12-08", "2026-01-01", "2026-12-01", 12},
		{PeriodYear, "2026-12-08", "2022-01-01", "2026-01-01", 5},
	}

	for _, tt := range tests {
		starts := bucketStarts(date(tt.anchor), tt.period)
		if len(starts) != tt.count {
			t.Fatalf("%s: got %d buckets, want %d", tt.period, len(starts), tt.count)
		}
		if got := dateutil.FormatDate(starts[0]); got != tt.first {
			t.Errorf("%s: first = %s, want %s", tt.period, got, tt.first)
		}
		if got := dateutil.FormatDate(starts[len(starts)-1]); got != tt.last {
			t.Errorf("%s: last = %s, want %s", tt.period, got, tt.last)
		}
	}
}

func TestTrendAnchorNeverPassesToday(t *testing.T) {
	now := date("2026-12-08")

	past, _ := trendAnchor("2026-02", now)
	if got := dateutil.FormatDate(past); got != "2026-02-28" {
		t.Errorf("past month anchor = %s, want 2026-02-28", got)
	}
	current, _ := trendAnchor("2026-12", now)
	if got := dateutil.FormatDate(current); got != "2026-12-08" {
		t.Errorf("current month anchor = %s, want 2026-12-08", got)
	}
}

func TestToPointsFillsEmptyBuckets(t *testing.T) {
	starts := []time.Time{date("2026-10-01"), date("2026-11-01"), date("2026-12-01")}
	totals := []transaction.PeriodTotal{
		{Start: date("2026-12-01"), Type: transaction.TypeExpense, Total: 45000},
		{Start: date("2026-10-01"), Type: transaction.TypeIncome, Total: 900000},
	}

	points := toPoints(starts, totals)

	want := []TrendPoint{
		{Start: "2026-10-01", Income: 900000},
		{Start: "2026-11-01"},
		{Start: "2026-12-01", Expense: 45000},
	}
	for i := range want {
		if points[i] != want[i] {
			t.Errorf("point %d = %+v, want %+v", i, points[i], want[i])
		}
	}
}
