package database

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	namespaceNotFound = 26
	indexNotFound     = 27
)

const (
	UsersCollection        = "users"
	AccountsCollection     = "accounts"
	CategoriesCollection   = "categories"
	TransactionsCollection = "transactions"
	BudgetsCollection      = "budgets"
)

func EnsureIndexes(ctx context.Context, db *mongo.Database) error {
	indexes := map[string][]mongo.IndexModel{
		UsersCollection: {
			{Keys: bson.D{{Key: "email", Value: 1}}, Options: options.Index().SetUnique(true)},
		},
		AccountsCollection: {
			{Keys: bson.D{{Key: "userId", Value: 1}}},
		},
		CategoriesCollection: {
			{Keys: bson.D{{Key: "userId", Value: 1}, {Key: "type", Value: 1}}},
		},
		TransactionsCollection: {
			{Keys: bson.D{{Key: "userId", Value: 1}, {Key: "date", Value: -1}, {Key: "createdAt", Value: -1}}},
			{Keys: bson.D{{Key: "userId", Value: 1}, {Key: "accountId", Value: 1}}},
			{Keys: bson.D{{Key: "userId", Value: 1}, {Key: "categoryId", Value: 1}, {Key: "date", Value: -1}}},
		},
		BudgetsCollection: {
			{
				Keys:    bson.D{{Key: "userId", Value: 1}, {Key: "month", Value: 1}, {Key: "categoryId", Value: 1}},
				Options: options.Index().SetUnique(true),
			},
		},
	}

	for collection, models := range indexes {
		if _, err := db.Collection(collection).Indexes().CreateMany(ctx, models); err != nil {
			return fmt.Errorf("create indexes for %s: %w", collection, err)
		}
	}
	return dropObsoleteIndexes(ctx, db)
}

var obsoleteIndexes = map[string][]string{
	TransactionsCollection: {"userId_1_date_-1"},
}

func dropObsoleteIndexes(ctx context.Context, db *mongo.Database) error {
	for collection, names := range obsoleteIndexes {
		for _, name := range names {
			err := db.Collection(collection).Indexes().DropOne(ctx, name)
			var cmdErr mongo.CommandError
			if err != nil && !(errors.As(err, &cmdErr) && (cmdErr.Code == indexNotFound || cmdErr.Code == namespaceNotFound)) {
				return fmt.Errorf("drop index %s.%s: %w", collection, name, err)
			}
		}
	}
	return nil
}
