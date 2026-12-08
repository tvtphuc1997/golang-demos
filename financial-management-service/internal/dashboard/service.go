package dashboard

import (
	"context"
	"sort"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"golang.org/x/sync/errgroup"

	"financial-management-service/internal/account"
	"financial-management-service/internal/category"
	"financial-management-service/internal/platform/dateutil"
	"financial-management-service/internal/platform/pagination"
	"financial-management-service/internal/transaction"
)

const recentTransactionsLimit = 5

type AccountLister interface {
	List(ctx context.Context, userID bson.ObjectID) ([]account.Response, error)
}

type CategoryLister interface {
	List(ctx context.Context, userID bson.ObjectID, categoryType string) ([]category.Response, error)
}

type TransactionLister interface {
	List(ctx context.Context, userID bson.ObjectID, filter transaction.ListFilter) ([]transaction.Response, pagination.Meta, error)
}

type TransactionStats interface {
	SumByType(ctx context.Context, userID bson.ObjectID, from, to time.Time) (income, expense int64, err error)
	SpentByCategory(ctx context.Context, userID bson.ObjectID, from, to time.Time) (map[bson.ObjectID]int64, error)
	SumByPeriod(ctx context.Context, userID bson.ObjectID, from, to time.Time, unit string) ([]transaction.PeriodTotal, error)
}

type Service interface {
	Get(ctx context.Context, userID bson.ObjectID, month string) (*Response, error)
	Trend(ctx context.Context, userID bson.ObjectID, month, period string) (*TrendResponse, error)
}

type service struct {
	accounts     AccountLister
	categories   CategoryLister
	transactions TransactionLister
	stats        TransactionStats
}

func NewService(accounts AccountLister, categories CategoryLister, transactions TransactionLister, stats TransactionStats) Service {
	return &service{accounts: accounts, categories: categories, transactions: transactions, stats: stats}
}

func (s *service) Get(ctx context.Context, userID bson.ObjectID, month string) (*Response, error) {
	if month == "" {
		month = dateutil.CurrentMonth()
	}
	from, to, err := dateutil.MonthRange(month)
	if err != nil {
		return nil, err
	}

	var (
		totalBalance, income, expense int64
		spending                      []CategorySpending
		recent                        []transaction.Response
	)
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() (err error) {
		totalBalance, err = s.totalBalance(gctx, userID)
		return err
	})
	g.Go(func() (err error) {
		income, expense, err = s.stats.SumByType(gctx, userID, from, to)
		return err
	})
	g.Go(func() (err error) {
		spending, err = s.spendingByCategory(gctx, userID, from, to)
		return err
	})
	g.Go(func() (err error) {
		recent, _, err = s.transactions.List(gctx, userID, transaction.ListFilter{
			Params: pagination.Params{Page: 1, Limit: recentTransactionsLimit},
		})
		return err
	})
	if err := g.Wait(); err != nil {
		return nil, err
	}

	return &Response{
		Month:              month,
		TotalBalance:       totalBalance,
		Income:             income,
		Expense:            expense,
		Net:                income - expense,
		SpendingByCategory: spending,
		RecentTransactions: recent,
	}, nil
}

func (s *service) totalBalance(ctx context.Context, userID bson.ObjectID) (int64, error) {
	accounts, err := s.accounts.List(ctx, userID)
	if err != nil {
		return 0, err
	}
	var total int64
	for _, a := range accounts {
		if !a.Archived {
			total += a.Balance
		}
	}
	return total, nil
}

func (s *service) spendingByCategory(ctx context.Context, userID bson.ObjectID, from, to time.Time) ([]CategorySpending, error) {
	spent, err := s.stats.SpentByCategory(ctx, userID, from, to)
	if err != nil {
		return nil, err
	}
	categories, err := s.categories.List(ctx, userID, category.TypeExpense)
	if err != nil {
		return nil, err
	}

	items := make([]CategorySpending, 0, len(spent))
	for _, c := range categories {
		id, _ := bson.ObjectIDFromHex(c.ID)
		if amount := spent[id]; amount > 0 {
			items = append(items, CategorySpending{
				CategoryID: c.ID,
				Name:       c.Name,
				Icon:       c.Icon,
				Color:      c.Color,
				Amount:     amount,
			})
		}
	}

	sort.Slice(items, func(i, j int) bool { return items[i].Amount > items[j].Amount })
	return items, nil
}
