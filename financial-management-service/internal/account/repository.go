package account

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
	Create(ctx context.Context, a *Account) error
	List(ctx context.Context, userID bson.ObjectID) ([]Account, error)
	FindByID(ctx context.Context, userID, id bson.ObjectID) (*Account, error)
	Update(ctx context.Context, a *Account) error
	Delete(ctx context.Context, userID, id bson.ObjectID) error
}

type mongoRepository struct {
	coll *mongo.Collection
}

func NewRepository(db *mongo.Database) Repository {
	return &mongoRepository{coll: db.Collection(database.AccountsCollection)}
}

func (r *mongoRepository) Create(ctx context.Context, a *Account) error {
	if _, err := r.coll.InsertOne(ctx, a); err != nil {
		return fmt.Errorf("insert account: %w", err)
	}
	return nil
}

func (r *mongoRepository) List(ctx context.Context, userID bson.ObjectID) ([]Account, error) {
	opts := options.Find().SetSort(bson.D{{Key: "archived", Value: 1}, {Key: "createdAt", Value: 1}})

	cursor, err := r.coll.Find(ctx, bson.M{"userId": userID}, opts)
	if err != nil {
		return nil, fmt.Errorf("find accounts: %w", err)
	}
	accounts := []Account{}
	if err := cursor.All(ctx, &accounts); err != nil {
		return nil, fmt.Errorf("decode accounts: %w", err)
	}
	return accounts, nil
}

func (r *mongoRepository) FindByID(ctx context.Context, userID, id bson.ObjectID) (*Account, error) {
	var a Account
	err := r.coll.FindOne(ctx, bson.M{"_id": id, "userId": userID}).Decode(&a)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, apperror.NotFound("account.not_found")
	}
	if err != nil {
		return nil, fmt.Errorf("find account: %w", err)
	}
	return &a, nil
}

func (r *mongoRepository) Update(ctx context.Context, a *Account) error {
	result, err := r.coll.ReplaceOne(ctx, bson.M{"_id": a.ID, "userId": a.UserID}, a)
	if err != nil {
		return fmt.Errorf("update account: %w", err)
	}
	if result.MatchedCount == 0 {
		return apperror.NotFound("account.not_found")
	}
	return nil
}

func (r *mongoRepository) Delete(ctx context.Context, userID, id bson.ObjectID) error {
	result, err := r.coll.DeleteOne(ctx, bson.M{"_id": id, "userId": userID})
	if err != nil {
		return fmt.Errorf("delete account: %w", err)
	}
	if result.DeletedCount == 0 {
		return apperror.NotFound("account.not_found")
	}
	return nil
}
