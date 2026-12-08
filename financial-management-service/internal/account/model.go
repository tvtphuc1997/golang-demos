package account

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	TypeCash    = "cash"
	TypeBank    = "bank"
	TypeCredit  = "credit"
	TypeEwallet = "ewallet"
)

type Account struct {
	ID             bson.ObjectID `bson:"_id"`
	UserID         bson.ObjectID `bson:"userId"`
	Name           string        `bson:"name"`
	Type           string        `bson:"type"`
	OpeningBalance int64         `bson:"openingBalance"`
	Color          string        `bson:"color"`
	Icon           string        `bson:"icon"`
	Archived       bool          `bson:"archived"`
	CreatedAt      time.Time     `bson:"createdAt"`
	UpdatedAt      time.Time     `bson:"updatedAt"`
}

var defaultIcons = map[string]string{
	TypeCash:    "payments",
	TypeBank:    "account_balance",
	TypeCredit:  "credit_card",
	TypeEwallet: "account_balance_wallet",
}

const defaultColor = "#2F6690"
