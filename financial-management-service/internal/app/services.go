package app

import (
	"go.mongodb.org/mongo-driver/v2/mongo"

	"financial-management-service/internal/account"
	"financial-management-service/internal/auth"
	"financial-management-service/internal/budget"
	"financial-management-service/internal/category"
	"financial-management-service/internal/dashboard"
	"financial-management-service/internal/platform/token"
	"financial-management-service/internal/transaction"
)

type Services struct {
	Auth         auth.Service
	Accounts     account.Service
	Categories   category.Service
	Transactions transaction.Service
	Budgets      budget.Service
	Dashboard    dashboard.Service
}

func NewServices(db *mongo.Database, tokens *token.Manager) Services {
	userRepo := auth.NewRepository(db)
	accountRepo := account.NewRepository(db)
	categoryRepo := category.NewRepository(db)
	transactionRepo := transaction.NewRepository(db)
	budgetRepo := budget.NewRepository(db)

	categories := category.NewService(categoryRepo, transactionRepo, budgetRepo)
	accounts := account.NewService(accountRepo, transactionRepo)
	transactions := transaction.NewService(transactionRepo, accounts, categories)

	return Services{
		Auth:         auth.NewService(userRepo, tokens, categories),
		Accounts:     accounts,
		Categories:   categories,
		Transactions: transactions,
		Budgets:      budget.NewService(budgetRepo, categories, transactionRepo),
		Dashboard:    dashboard.NewService(accounts, categories, transactions, transactionRepo),
	}
}
