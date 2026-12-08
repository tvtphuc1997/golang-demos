//go:build integration

package database

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func TestEnsureIndexesReplacesObsoleteOnes(t *testing.T) {
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		uri = "mongodb://localhost:27017"
	}
	ctx := context.Background()
	client, db, err := Connect(ctx, uri, fmt.Sprintf("finance_it_%d", time.Now().UnixNano()))
	if err != nil {
		t.Skipf("MongoDB not reachable: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Drop(ctx)
		_ = client.Disconnect(ctx)
	})

	if err := EnsureIndexes(ctx, db); err != nil {
		t.Fatalf("on an empty database: %v", err)
	}
	if _, err := db.Collection(TransactionsCollection).Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "userId", Value: 1}, {Key: "date", Value: -1}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := EnsureIndexes(ctx, db); err != nil {
		t.Fatal(err)
	}

	specs, err := db.Collection(TransactionsCollection).Indexes().ListSpecifications(ctx)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, s := range specs {
		names[s.Name] = true
	}
	if names["userId_1_date_-1"] || !names["userId_1_date_-1_createdAt_-1"] {
		t.Errorf("indexes = %v", names)
	}
}
