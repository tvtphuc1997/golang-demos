package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"financial-management-service/internal/app"
	"financial-management-service/internal/auth"
	"financial-management-service/internal/config"
	"financial-management-service/internal/database"
	"financial-management-service/internal/platform/apperror"
	"financial-management-service/internal/platform/token"
)

type options struct {
	email    string
	password string
	name     string
	months   int
	reset    bool
}

func main() {
	var opts options
	flag.StringVar(&opts.email, "email", "demo@example.com", "email of the demo user")
	flag.StringVar(&opts.password, "password", "password123", "password of the demo user")
	flag.StringVar(&opts.name, "name", "Demo User", "name of the demo user")
	flag.IntVar(&opts.months, "months", 30, "months of history to generate (including this month)")
	flag.BoolVar(&opts.reset, "reset", false, "if the user exists, delete their data and seed again")
	flag.Parse()

	if err := run(opts); err != nil {
		slog.Error("seed failed", "error", err)
		os.Exit(1)
	}
}

func run(opts options) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx := context.Background()

	client, db, err := database.Connect(ctx, cfg.MongoURI, cfg.MongoDB)
	if err != nil {
		return err
	}
	defer func() { _ = client.Disconnect(ctx) }()

	if err := database.EnsureIndexes(ctx, db); err != nil {
		return err
	}

	services := app.NewServices(db, token.NewManager(cfg.JWTSecret, cfg.JWTTTL))

	userID, err := prepareUser(ctx, db, services, opts)
	if err != nil {
		return err
	}

	start := time.Now()
	summary, err := newGenerator(services, userID, opts.months).run(ctx)
	if err != nil {
		return err
	}

	fmt.Printf("\nSeeded %s/%s in %s\n", cfg.MongoURI, cfg.MongoDB, time.Since(start).Round(time.Millisecond))
	fmt.Printf("  %d accounts, %d transactions, %d budgets\n", summary.accounts, summary.transactions, summary.budgets)
	fmt.Printf("  Log in with %s / %s\n", opts.email, opts.password)
	return nil
}

func prepareUser(ctx context.Context, db *mongo.Database, services app.Services, opts options) (bson.ObjectID, error) {
	registered, err := services.Auth.Register(ctx, auth.RegisterRequest{
		Name:     opts.name,
		Email:    opts.email,
		Password: opts.password,
		Currency: "VND",
	})
	if err == nil {
		fmt.Printf("Created user %s\n", opts.email)
		return bson.ObjectIDFromHex(registered.User.ID)
	}

	var appErr *apperror.Error
	if !asConflict(err, &appErr) {
		return bson.NilObjectID, err
	}
	if !opts.reset {
		return bson.NilObjectID, fmt.Errorf("user %s already exists: run with -reset to replace their data", opts.email)
	}

	session, err := services.Auth.Login(ctx, auth.LoginRequest{Email: opts.email, Password: opts.password})
	if err != nil {
		return bson.NilObjectID, fmt.Errorf("user %s exists but the password does not match: %w", opts.email, err)
	}
	userID, err := bson.ObjectIDFromHex(session.User.ID)
	if err != nil {
		return bson.NilObjectID, err
	}

	for _, collection := range []string{
		database.TransactionsCollection,
		database.BudgetsCollection,
		database.AccountsCollection,
		database.CategoriesCollection,
	} {
		if _, err := db.Collection(collection).DeleteMany(ctx, bson.M{"userId": userID}); err != nil {
			return bson.NilObjectID, fmt.Errorf("clear %s: %w", collection, err)
		}
	}
	if err := services.Categories.SeedDefaults(ctx, userID); err != nil {
		return bson.NilObjectID, err
	}
	fmt.Printf("Cleared the data of %s\n", opts.email)
	return userID, nil
}

func asConflict(err error, target **apperror.Error) bool {
	e, ok := err.(*apperror.Error)
	if ok && e.Code == apperror.CodeConflict {
		*target = e
		return true
	}
	return false
}
