package transaction

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"golang.org/x/sync/errgroup"

	"financial-management-service/internal/database"
	"financial-management-service/internal/platform/apperror"
)

type Repository interface {
	Create(ctx context.Context, t *Transaction) error
	FindByID(ctx context.Context, userID, id bson.ObjectID) (*Transaction, error)
	List(ctx context.Context, q Query) ([]Transaction, int64, error)
	Update(ctx context.Context, t *Transaction) error
	Delete(ctx context.Context, userID, id bson.ObjectID) error

	NetByAccount(ctx context.Context, userID bson.ObjectID) (map[bson.ObjectID]int64, error)
	CountByAccount(ctx context.Context, userID, accountID bson.ObjectID) (int64, error)
	CountByCategory(ctx context.Context, userID, categoryID bson.ObjectID) (int64, error)
	SumByType(ctx context.Context, userID bson.ObjectID, from, to time.Time) (income, expense int64, err error)
	SpentByCategory(ctx context.Context, userID bson.ObjectID, from, to time.Time) (map[bson.ObjectID]int64, error)

	SumByPeriod(ctx context.Context, userID bson.ObjectID, from, to time.Time, unit string) ([]PeriodTotal, error)
}

type mongoRepository struct {
	coll *mongo.Collection
}

func NewRepository(db *mongo.Database) Repository {
	return &mongoRepository{coll: db.Collection(database.TransactionsCollection)}
}

func (r *mongoRepository) Create(ctx context.Context, t *Transaction) error {
	if _, err := r.coll.InsertOne(ctx, t); err != nil {
		return fmt.Errorf("insert transaction: %w", err)
	}
	return nil
}

func (r *mongoRepository) FindByID(ctx context.Context, userID, id bson.ObjectID) (*Transaction, error) {
	var t Transaction
	err := r.coll.FindOne(ctx, bson.M{"_id": id, "userId": userID}).Decode(&t)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, apperror.NotFound("transaction.not_found")
	}
	if err != nil {
		return nil, fmt.Errorf("find transaction: %w", err)
	}
	return &t, nil
}

func (r *mongoRepository) List(ctx context.Context, q Query) ([]Transaction, int64, error) {
	filter := buildFilter(q)
	opts := options.Find().
		SetSort(bson.D{{Key: "date", Value: -1}, {Key: "createdAt", Value: -1}}).
		SetSkip(q.Skip).
		SetLimit(q.Limit)

	var (
		total int64
		items = []Transaction{}
	)
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() (err error) {
		if total, err = r.coll.CountDocuments(gctx, filter); err != nil {
			return fmt.Errorf("count transactions: %w", err)
		}
		return nil
	})
	g.Go(func() error {
		cursor, err := r.coll.Find(gctx, filter, opts)
		if err != nil {
			return fmt.Errorf("find transactions: %w", err)
		}
		if err := cursor.All(gctx, &items); err != nil {
			return fmt.Errorf("decode transactions: %w", err)
		}
		return nil
	})
	if err := g.Wait(); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *mongoRepository) Update(ctx context.Context, t *Transaction) error {
	result, err := r.coll.ReplaceOne(ctx, bson.M{"_id": t.ID, "userId": t.UserID}, t)
	if err != nil {
		return fmt.Errorf("update transaction: %w", err)
	}
	if result.MatchedCount == 0 {
		return apperror.NotFound("transaction.not_found")
	}
	return nil
}

func (r *mongoRepository) Delete(ctx context.Context, userID, id bson.ObjectID) error {
	result, err := r.coll.DeleteOne(ctx, bson.M{"_id": id, "userId": userID})
	if err != nil {
		return fmt.Errorf("delete transaction: %w", err)
	}
	if result.DeletedCount == 0 {
		return apperror.NotFound("transaction.not_found")
	}
	return nil
}

func (r *mongoRepository) NetByAccount(ctx context.Context, userID bson.ObjectID) (map[bson.ObjectID]int64, error) {
	signedAmount := bson.M{"$cond": bson.A{
		bson.M{"$eq": bson.A{"$type", TypeIncome}},
		"$amount",
		bson.M{"$multiply": bson.A{"$amount", -1}},
	}}

	pipeline := bson.A{
		bson.M{"$match": bson.M{"userId": userID}},
		bson.M{"$group": bson.M{"_id": "$accountId", "total": bson.M{"$sum": signedAmount}}},
	}
	return r.sumGroups(ctx, pipeline)
}

func (r *mongoRepository) CountByAccount(ctx context.Context, userID, accountID bson.ObjectID) (int64, error) {
	return r.count(ctx, bson.M{"userId": userID, "accountId": accountID})
}

func (r *mongoRepository) CountByCategory(ctx context.Context, userID, categoryID bson.ObjectID) (int64, error) {
	return r.count(ctx, bson.M{"userId": userID, "categoryId": categoryID})
}

func (r *mongoRepository) SumByType(ctx context.Context, userID bson.ObjectID, from, to time.Time) (int64, int64, error) {
	pipeline := bson.A{
		bson.M{"$match": bson.M{"userId": userID, "date": bson.M{"$gte": from, "$lt": to}}},
		bson.M{"$group": bson.M{"_id": "$type", "total": bson.M{"$sum": "$amount"}}},
	}

	cursor, err := r.coll.Aggregate(ctx, pipeline)
	if err != nil {
		return 0, 0, fmt.Errorf("sum transactions by type: %w", err)
	}
	var rows []struct {
		Type  string `bson:"_id"`
		Total int64  `bson:"total"`
	}
	if err := cursor.All(ctx, &rows); err != nil {
		return 0, 0, fmt.Errorf("decode sums by type: %w", err)
	}

	var income, expense int64
	for _, row := range rows {
		switch row.Type {
		case TypeIncome:
			income = row.Total
		case TypeExpense:
			expense = row.Total
		}
	}
	return income, expense, nil
}

func (r *mongoRepository) SpentByCategory(ctx context.Context, userID bson.ObjectID, from, to time.Time) (map[bson.ObjectID]int64, error) {
	pipeline := bson.A{
		bson.M{"$match": bson.M{
			"userId": userID,
			"type":   TypeExpense,
			"date":   bson.M{"$gte": from, "$lt": to},
		}},
		bson.M{"$group": bson.M{"_id": "$categoryId", "total": bson.M{"$sum": "$amount"}}},
	}
	return r.sumGroups(ctx, pipeline)
}

func (r *mongoRepository) SumByPeriod(ctx context.Context, userID bson.ObjectID, from, to time.Time, unit string) ([]PeriodTotal, error) {
	trunc := bson.M{"date": "$date", "unit": unit}
	if unit == "week" {
		trunc["startOfWeek"] = "monday"
	}

	pipeline := bson.A{
		bson.M{"$match": bson.M{"userId": userID, "date": bson.M{"$gte": from, "$lt": to}}},
		bson.M{"$group": bson.M{
			"_id":   bson.M{"start": bson.M{"$dateTrunc": trunc}, "type": "$type"},
			"total": bson.M{"$sum": "$amount"},
		}},
	}

	cursor, err := r.coll.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("sum transactions by period: %w", err)
	}
	var rows []struct {
		ID struct {
			Start time.Time `bson:"start"`
			Type  string    `bson:"type"`
		} `bson:"_id"`
		Total int64 `bson:"total"`
	}
	if err := cursor.All(ctx, &rows); err != nil {
		return nil, fmt.Errorf("decode sums by period: %w", err)
	}

	totals := make([]PeriodTotal, 0, len(rows))
	for _, row := range rows {
		totals = append(totals, PeriodTotal{Start: row.ID.Start, Type: row.ID.Type, Total: row.Total})
	}
	return totals, nil
}

func (r *mongoRepository) count(ctx context.Context, filter bson.M) (int64, error) {
	n, err := r.coll.CountDocuments(ctx, filter)
	if err != nil {
		return 0, fmt.Errorf("count transactions: %w", err)
	}
	return n, nil
}

func (r *mongoRepository) sumGroups(ctx context.Context, pipeline bson.A) (map[bson.ObjectID]int64, error) {
	cursor, err := r.coll.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("aggregate transactions: %w", err)
	}
	var rows []struct {
		ID    bson.ObjectID `bson:"_id"`
		Total int64         `bson:"total"`
	}
	if err := cursor.All(ctx, &rows); err != nil {
		return nil, fmt.Errorf("decode aggregation: %w", err)
	}

	totals := make(map[bson.ObjectID]int64, len(rows))
	for _, row := range rows {
		totals[row.ID] = row.Total
	}
	return totals, nil
}

func buildFilter(q Query) bson.M {
	filter := bson.M{"userId": q.UserID}

	if q.AccountID != nil {
		filter["accountId"] = *q.AccountID
	}
	if q.CategoryID != nil {
		filter["categoryId"] = *q.CategoryID
	}
	if q.Type != "" {
		filter["type"] = q.Type
	}

	date := bson.M{}
	if q.From != nil {
		date["$gte"] = *q.From
	}
	if q.To != nil {
		date["$lt"] = *q.To
	}
	if len(date) > 0 {
		filter["date"] = date
	}

	if q.Text != "" {
		filter["note"] = bson.M{"$regex": regexp.QuoteMeta(q.Text), "$options": "i"}
	}
	return filter
}
