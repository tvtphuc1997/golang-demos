package transaction

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	TypeIncome  = "income"
	TypeExpense = "expense"
)

type Transaction struct {
	ID         bson.ObjectID `bson:"_id"`
	UserID     bson.ObjectID `bson:"userId"`
	AccountID  bson.ObjectID `bson:"accountId"`
	CategoryID bson.ObjectID `bson:"categoryId"`
	Type       string        `bson:"type"`
	Amount     int64         `bson:"amount"`
	Date       time.Time     `bson:"date"`
	Note       string        `bson:"note"`
	CreatedAt  time.Time     `bson:"createdAt"`
	UpdatedAt  time.Time     `bson:"updatedAt"`
}

type PeriodTotal struct {
	Start time.Time
	Type  string
	Total int64
}

type Query struct {
	UserID     bson.ObjectID
	AccountID  *bson.ObjectID
	CategoryID *bson.ObjectID
	Type       string
	From       *time.Time
	To         *time.Time
	Text       string
	Skip       int64
	Limit      int64
}
