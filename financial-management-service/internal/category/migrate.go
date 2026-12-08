package category

import (
	"context"
	"fmt"
	"log/slog"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"financial-management-service/internal/database"
	"financial-management-service/internal/platform/i18n"
)

func MigrateDefaultKeys(ctx context.Context, db *mongo.Database) error {
	coll := db.Collection(database.CategoriesCollection)
	var total int64
	for _, d := range defaultCategories {
		var names []string
		for _, lang := range []i18n.Lang{i18n.EN, i18n.VI} {
			names = append(names, defaultName(d.Key, lang))
		}
		res, err := coll.UpdateMany(ctx,
			bson.M{"key": bson.M{"$exists": false}, "type": d.Type, "name": bson.M{"$in": names}},
			bson.M{"$set": bson.M{"key": d.Key, "name": defaultName(d.Key, i18n.Default)}},
		)
		if err != nil {
			return fmt.Errorf("migrate default category %s: %w", d.Key, err)
		}
		total += res.ModifiedCount
	}
	if total > 0 {
		slog.InfoContext(ctx, "default categories now follow the request language", "updated", total)
	}
	return nil
}
