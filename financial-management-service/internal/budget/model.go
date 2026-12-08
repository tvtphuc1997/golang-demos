package budget

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Budget struct {
	ID         bson.ObjectID `bson:"_id"`
	UserID     bson.ObjectID `bson:"userId"`
	CategoryID bson.ObjectID `bson:"categoryId"`
	Month      string        `bson:"month"`
	Amount     int64         `bson:"amount"`
	CreatedAt  time.Time     `bson:"createdAt"`
	UpdatedAt  time.Time     `bson:"updatedAt"`
}
