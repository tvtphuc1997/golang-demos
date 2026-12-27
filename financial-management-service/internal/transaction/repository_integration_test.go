//go:build integration

package transaction

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"financial-management-service/internal/database"
)

func TestSumByPeriodAgainstMongo(t *testing.T) {
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		uri = "mongodb://localhost:27017"
	}
	ctx := context.Background()

	client, db, err := database.Connect(ctx, uri, fmt.Sprintf("finance_it_%d", time.Now().UnixNano()))
	if err != nil {
		t.Skipf("MongoDB not reachable: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Drop(ctx)
		_ = client.Disconnect(ctx)
	})

	repo := NewRepository(db)
	userID := bson.NewObjectID()
	add := func(date, typ string, amount int64) {
		d, _ := time.Parse("2006-01-02", date)
		err := repo.Create(ctx, &Transaction{ID: bson.NewObjectID(), UserID: userID, Type: typ, Amount: amount, Date: d})
		if err != nil {
			t.Fatal(err)
		}
	}
	add("2026-12-07", TypeExpense, 100)
	add("2026-12-13", TypeExpense, 50)
	add("2026-12-14", TypeIncome, 900)
	add("2026-11-30", TypeExpense, 7)
	add("2025-06-01", TypeIncome, 1)

	from, _ := time.Parse("2006-01-02", "2025-01-01")
	to, _ := time.Parse("2006-01-02", "2027-01-01")

	sums := func(unit string) map[string]int64 {
		rows, err := repo.SumByPeriod(ctx, userID, from, to, unit)
		if err != nil {
			t.Fatalf("%s: %v", unit, err)
		}
		out := map[string]int64{}
		for _, r := range rows {
			out[r.Start.UTC().Format("2006-01-02")+" "+r.Type] = r.Total
		}
		return out
	}

	day := sums("day")
	if day["2026-12-07 expense"] != 100 || day["2026-12-13 expense"] != 50 || day["2026-12-14 income"] != 900 {
		t.Errorf("daily sums = %v", day)
	}
	week := sums("week")
	if week["2026-12-07 expense"] != 150 || week["2026-12-14 income"] != 900 || week["2026-11-30 expense"] != 7 {
		t.Errorf("weekly sums = %v", week)
	}
	month := sums("month")
	if month["2026-12-01 expense"] != 150 || month["2026-12-01 income"] != 900 || month["2026-11-01 expense"] != 7 {
		t.Errorf("monthly sums = %v", month)
	}
	year := sums("year")
	if year["2026-01-01 expense"] != 157 || year["2025-01-01 income"] != 1 {
		t.Errorf("yearly sums = %v", year)
	}
}
