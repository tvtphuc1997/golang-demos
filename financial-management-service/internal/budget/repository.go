package budget

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"financial-management-service/internal/database"
	"financial-management-service/internal/platform/apperror"
)

type Repository interface {
	Create(ctx context.Context, b *Budget) error
	ListByMonth(ctx context.Context, userID bson.ObjectID, month string) ([]Budget, error)
	FindByID(ctx context.Context, userID, id bson.ObjectID) (*Budget, error)
	Update(ctx context.Context, b *Budget) error
	Delete(ctx context.Context, userID, id bson.ObjectID) error
	DeleteByCategory(ctx context.Context, userID, categoryID bson.ObjectID) error
}

type mongoRepository struct {
	coll *mongo.Collection
}

func NewRepository(db *mongo.Database) Repository {
	return &mongoRepository{coll: db.Collection(database.BudgetsCollection)}
}

func (r *mongoRepository) Create(ctx context.Context, b *Budget) error {
	_, err := r.coll.InsertOne(ctx, b)
	if mongo.IsDuplicateKeyError(err) {
		return apperror.Conflict("budget.exists")
	}
	if err != nil {
		return fmt.Errorf("insert budget: %w", err)
	}
	return nil
}

func (r *mongoRepository) ListByMonth(ctx context.Context, userID bson.ObjectID, month string) ([]Budget, error) {
	opts := options.Find().SetSort(bson.D{{Key: "createdAt", Value: 1}})

	cursor, err := r.coll.Find(ctx, bson.M{"userId": userID, "month": month}, opts)
	if err != nil {
		return nil, fmt.Errorf("find budgets: %w", err)
	}
	var budgets []Budget
	if err := cursor.All(ctx, &budgets); err != nil {
		return nil, fmt.Errorf("decode budgets: %w", err)
	}
	return budgets, nil
}

func (r *mongoRepository) FindByID(ctx context.Context, userID, id bson.ObjectID) (*Budget, error) {
	var b Budget
	err := r.coll.FindOne(ctx, bson.M{"_id": id, "userId": userID}).Decode(&b)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, apperror.NotFound("budget.not_found")
	}
	if err != nil {
		return nil, fmt.Errorf("find budget: %w", err)
	}
	return &b, nil
}

func (r *mongoRepository) Update(ctx context.Context, b *Budget) error {
	result, err := r.coll.ReplaceOne(ctx, bson.M{"_id": b.ID, "userId": b.UserID}, b)
	if err != nil {
		return fmt.Errorf("update budget: %w", err)
	}
	if result.MatchedCount == 0 {
		return apperror.NotFound("budget.not_found")
	}
	return nil
}

func (r *mongoRepository) Delete(ctx context.Context, userID, id bson.ObjectID) error {
	result, err := r.coll.DeleteOne(ctx, bson.M{"_id": id, "userId": userID})
	if err != nil {
		return fmt.Errorf("delete budget: %w", err)
	}
	if result.DeletedCount == 0 {
		return apperror.NotFound("budget.not_found")
	}
	return nil
}

func (r *mongoRepository) DeleteByCategory(ctx context.Context, userID, categoryID bson.ObjectID) error {
	if _, err := r.coll.DeleteMany(ctx, bson.M{"userId": userID, "categoryId": categoryID}); err != nil {
		return fmt.Errorf("delete budgets of category: %w", err)
	}
	return nil
}
