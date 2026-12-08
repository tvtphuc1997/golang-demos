package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"financial-management-service/internal/account"
	"financial-management-service/internal/auth"
	"financial-management-service/internal/budget"
	"financial-management-service/internal/category"
	"financial-management-service/internal/config"
	"financial-management-service/internal/dashboard"
	"financial-management-service/internal/database"
	"financial-management-service/internal/platform/token"
	"financial-management-service/internal/transaction"
)

const shutdownTimeout = 10 * time.Second

type App struct {
	client *mongo.Client
	server *http.Server
}

func New(ctx context.Context, cfg config.Config) (*App, error) {
	client, db, err := database.Connect(ctx, cfg.MongoURI, cfg.MongoDB)
	if err != nil {
		return nil, err
	}
	if err := database.EnsureIndexes(ctx, db); err != nil {
		_ = client.Disconnect(ctx)
		return nil, err
	}
	if err := category.MigrateDefaultKeys(ctx, db); err != nil {
		_ = client.Disconnect(ctx)
		return nil, err
	}

	tokens := token.NewManager(cfg.JWTSecret, cfg.JWTTTL)

	services := NewServices(db, tokens)

	router := newRouter(cfg, tokens, handlers{
		auth:        auth.NewHandler(services.Auth),
		account:     account.NewHandler(services.Accounts),
		category:    category.NewHandler(services.Categories),
		transaction: transaction.NewHandler(services.Transactions),
		budget:      budget.NewHandler(services.Budgets),
		dashboard:   dashboard.NewHandler(services.Dashboard),
	})

	return &App{
		client: client,
		server: &http.Server{
			Addr:              ":" + cfg.Port,
			Handler:           router,
			ReadHeaderTimeout: 10 * time.Second,
			ReadTimeout:       30 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       2 * time.Minute,
		},
	}, nil
}

func (a *App) Run(ctx context.Context) error {
	serverErr := make(chan error, 1)
	go func() {
		slog.Info("server started", "addr", a.server.Addr)
		if err := a.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
		close(serverErr)
	}()

	select {
	case err := <-serverErr:
		_ = a.client.Disconnect(context.Background())
		return err
	case <-ctx.Done():
		slog.Info("shutting down")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	return errors.Join(
		a.server.Shutdown(shutdownCtx),
		a.client.Disconnect(shutdownCtx),
	)
}
