//go:build integration

package category

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"financial-management-service/internal/database"
	"financial-management-service/internal/platform/i18n"
)

type noTransactions struct{}

func (noTransactions) CountByCategory(context.Context, bson.ObjectID, bson.ObjectID) (int64, error) {
	return 0, nil
}

type noBudgets struct{}

func (noBudgets) DeleteByCategory(context.Context, bson.ObjectID, bson.ObjectID) error { return nil }

func TestCategoryNamesFollowTheLanguage(t *testing.T) {
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		uri = "mongodb://localhost:27017"
	}
	ctx := context.Background()
	client, db, err := database.Connect(ctx, uri, fmt.Sprintf("finance_it_%d", time.Now().UnixNano()))
	if err != nil {
		t.Skipf("MongoDB not reachable: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Drop(ctx)
		_ = client.Disconnect(ctx)
	})

	svc := NewService(NewRepository(db), noTransactions{}, noBudgets{})
	userID := bson.NewObjectID()
	if err := svc.SeedDefaults(ctx, userID); err != nil {
		t.Fatal(err)
	}
	vi := i18n.WithLang(ctx, i18n.VI)
	en := i18n.WithLang(ctx, i18n.EN)

	names := func(ctx context.Context) map[string]Response {
		list, err := svc.List(ctx, userID, "")
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]Response{}
		for _, c := range list {
			out[c.Name] = c
		}
		return out
	}

	food, ok := names(vi)["Ăn uống"]
	if !ok || food.Key != "food_drinks" {
		t.Fatalf("Vietnamese list has no Ăn uống: %v", names(vi))
	}
	if _, ok := names(en)["Food & Drinks"]; !ok {
		t.Fatal("English list has no Food & Drinks")
	}

	id, _ := bson.ObjectIDFromHex(food.ID)
	if _, err := svc.Update(vi, userID, id, UpdateRequest{Names: food.Names, Color: "#2F6690"}); err != nil {
		t.Fatal(err)
	}
	if got := names(en)["Food & Drinks"]; got.Key != "food_drinks" || got.Color != "#2F6690" {
		t.Errorf("changing only the color must keep the translation, got %+v", got)
	}

	if _, err := svc.Update(vi, userID, id, UpdateRequest{Names: map[string]string{"vi": "Cà phê"}}); err != nil {
		t.Fatal(err)
	}
	if got, ok := names(en)["Cà phê"]; !ok || got.Key != "" {
		t.Errorf("a name given in one language shows in every language, got %v", names(en))
	}

	created, err := svc.Create(vi, userID, CreateRequest{
		Names: map[string]string{"en": " Pets ", "vi": "Thú cưng"},
		Type:  TypeExpense,
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.Name != "Thú cưng" {
		t.Errorf("vi name = %q", created.Name)
	}
	if got, ok := names(en)["Pets"]; !ok || got.Names["vi"] != "Thú cưng" {
		t.Errorf("en list = %v", names(en))
	}
	if _, err := svc.Create(en, userID, CreateRequest{Names: map[string]string{"en": "  "}, Type: TypeExpense}); err == nil {
		t.Error("a category without any name must be rejected")
	}

	legacyUser := bson.NewObjectID()
	_, err = db.Collection(database.CategoriesCollection).InsertMany(ctx, []any{
		Category{ID: bson.NewObjectID(), UserID: legacyUser, Name: "Lương", Type: TypeIncome},
		Category{ID: bson.NewObjectID(), UserID: legacyUser, Name: "My own", Type: TypeExpense},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := MigrateDefaultKeys(ctx, db); err != nil {
		t.Fatal(err)
	}
	legacy, _ := svc.List(en, legacyUser, "")
	got := map[string]string{}
	for _, c := range legacy {
		got[c.Name] = c.Key
	}
	if got["Salary"] != "salary" || got["My own"] != "" {
		t.Errorf("after migration = %v", got)
	}
}
