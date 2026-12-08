package objectid

import (
	"go.mongodb.org/mongo-driver/v2/bson"

	"financial-management-service/internal/platform/apperror"
)

func Parse(value, field string) (bson.ObjectID, error) {
	id, err := bson.ObjectIDFromHex(value)
	if err != nil {
		return bson.NilObjectID, apperror.Validation("input.id").With("field", field)
	}
	return id, nil
}
