package category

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
	Create(ctx context.Context, c *Category) error
	CreateMany(ctx context.Context, categories []Category) error
	List(ctx context.Context, userID bson.ObjectID, categoryType string) ([]Category, error)
	FindByID(ctx context.Context, userID, id bson.ObjectID) (*Category, error)
	Update(ctx context.Context, c *Category) error
	Delete(ctx context.Context, userID, id bson.ObjectID) error
}

type mongoRepository struct {
	coll *mongo.Collection
}

func NewRepository(db *mongo.Database) Repository {
	return &mongoRepository{coll: db.Collection(database.CategoriesCollection)}
}

func (r *mongoRepository) Create(ctx context.Context, c *Category) error {
	if _, err := r.coll.InsertOne(ctx, c); err != nil {
		return fmt.Errorf("insert category: %w", err)
	}
	return nil
}

func (r *mongoRepository) CreateMany(ctx context.Context, categories []Category) error {
	if len(categories) == 0 {
		return nil
	}
	if _, err := r.coll.InsertMany(ctx, categories); err != nil {
		return fmt.Errorf("insert categories: %w", err)
	}
	return nil
}

func (r *mongoRepository) List(ctx context.Context, userID bson.ObjectID, categoryType string) ([]Category, error) {
	filter := bson.M{"userId": userID}
	if categoryType != "" {
		filter["type"] = categoryType
	}
	opts := options.Find().SetSort(bson.D{{Key: "type", Value: 1}, {Key: "name", Value: 1}})

	cursor, err := r.coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("find categories: %w", err)
	}
	var categories []Category
	if err := cursor.All(ctx, &categories); err != nil {
		return nil, fmt.Errorf("decode categories: %w", err)
	}
	return categories, nil
}

func (r *mongoRepository) FindByID(ctx context.Context, userID, id bson.ObjectID) (*Category, error) {
	var c Category
	err := r.coll.FindOne(ctx, bson.M{"_id": id, "userId": userID}).Decode(&c)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, apperror.NotFound("category.not_found")
	}
	if err != nil {
		return nil, fmt.Errorf("find category: %w", err)
	}
	return &c, nil
}

func (r *mongoRepository) Update(ctx context.Context, c *Category) error {
	result, err := r.coll.ReplaceOne(ctx, bson.M{"_id": c.ID, "userId": c.UserID}, c)
	if err != nil {
		return fmt.Errorf("update category: %w", err)
	}
	if result.MatchedCount == 0 {
		return apperror.NotFound("category.not_found")
	}
	return nil
}

func (r *mongoRepository) Delete(ctx context.Context, userID, id bson.ObjectID) error {
	result, err := r.coll.DeleteOne(ctx, bson.M{"_id": id, "userId": userID})
	if err != nil {
		return fmt.Errorf("delete category: %w", err)
	}
	if result.DeletedCount == 0 {
		return apperror.NotFound("category.not_found")
	}
	return nil
}
