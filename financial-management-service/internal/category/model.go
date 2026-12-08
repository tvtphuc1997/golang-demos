package category

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"financial-management-service/internal/platform/i18n"
)

const (
	TypeIncome  = "income"
	TypeExpense = "expense"
)

type Category struct {
	ID        bson.ObjectID     `bson:"_id"`
	UserID    bson.ObjectID     `bson:"userId"`
	Name      string            `bson:"name"`
	Key       string            `bson:"key,omitempty"`
	Names     map[string]string `bson:"names,omitempty"`
	Type      string            `bson:"type"`
	Icon      string            `bson:"icon"`
	Color     string            `bson:"color"`
	CreatedAt time.Time         `bson:"createdAt"`
	UpdatedAt time.Time         `bson:"updatedAt"`
}

type defaultCategory struct {
	Key, Type, Icon, Color string
}

var defaultCategories = []defaultCategory{
	{"food_drinks", TypeExpense, "restaurant", "#C0563F"},
	{"transport", TypeExpense, "directions_car", "#2F6690"},
	{"shopping", TypeExpense, "shopping_bag", "#A34D6D"},
	{"bills_utilities", TypeExpense, "receipt_long", "#D08C3A"},
	{"housing", TypeExpense, "home", "#6B5B4E"},
	{"entertainment", TypeExpense, "movie", "#7A4E8C"},
	{"health", TypeExpense, "favorite", "#2F7F7A"},
	{"education", TypeExpense, "school", "#3D4F8F"},
	{"other_expense", TypeExpense, "more_horiz", "#5F6B73"},
	{"salary", TypeIncome, "payments", "#3F7D5A"},
	{"bonus", TypeIncome, "redeem", "#7E8C3A"},
	{"investment", TypeIncome, "trending_up", "#2F7F7A"},
	{"gift", TypeIncome, "card_giftcard", "#B5852A"},
	{"other_income", TypeIncome, "attach_money", "#5F6B73"},
}

func defaultName(key string, lang i18n.Lang) string {
	return i18n.T(lang, "category.default."+key, nil)
}

func (c *Category) displayName(lang i18n.Lang) string {
	if c.Key != "" {
		return defaultName(c.Key, lang)
	}
	if name := c.Names[string(lang)]; name != "" {
		return name
	}
	return c.Name
}

func (c *Category) names() map[string]string {
	if c.Key == "" {
		return c.Names
	}
	names := map[string]string{}
	for _, lang := range i18n.Languages() {
		names[string(lang)] = defaultName(c.Key, lang)
	}
	return names
}

func (c *Category) matchesDefault(names map[string]string) bool {
	if c.Key == "" {
		return false
	}
	for _, lang := range i18n.Languages() {
		if names[string(lang)] != defaultName(c.Key, lang) {
			return false
		}
	}
	return true
}

func (c *Category) rename(names map[string]string) {
	c.Key = ""
	c.Names = names
	c.Name = primaryName(names)
}

func primaryName(names map[string]string) string {
	for _, lang := range i18n.Languages() {
		if name := names[string(lang)]; name != "" {
			return name
		}
	}
	return ""
}
