package budget

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"golang.org/x/sync/errgroup"

	"financial-management-service/internal/category"
	"financial-management-service/internal/platform/apperror"
	"financial-management-service/internal/platform/dateutil"
	"financial-management-service/internal/platform/objectid"
)

type CategoryFinder interface {
	Get(ctx context.Context, userID, id bson.ObjectID) (*category.Response, error)
}

type SpendingStats interface {
	SpentByCategory(ctx context.Context, userID bson.ObjectID, from, to time.Time) (map[bson.ObjectID]int64, error)
}

type Service interface {
	List(ctx context.Context, userID bson.ObjectID, month string) ([]Response, error)
	Create(ctx context.Context, userID bson.ObjectID, req CreateRequest) (*Response, error)
	Update(ctx context.Context, userID, id bson.ObjectID, req UpdateRequest) (*Response, error)
	Delete(ctx context.Context, userID, id bson.ObjectID) error
}

type service struct {
	repo       Repository
	categories CategoryFinder
	spending   SpendingStats
}

func NewService(repo Repository, categories CategoryFinder, spending SpendingStats) Service {
	return &service{repo: repo, categories: categories, spending: spending}
}

func (s *service) List(ctx context.Context, userID bson.ObjectID, month string) ([]Response, error) {
	if month == "" {
		month = dateutil.CurrentMonth()
	}
	var (
		spent   map[bson.ObjectID]int64
		budgets []Budget
	)
	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() (err error) {
		spent, err = s.spentInMonth(gctx, userID, month)
		return err
	})
	g.Go(func() (err error) {
		budgets, err = s.repo.ListByMonth(gctx, userID, month)
		return err
	})
	if err := g.Wait(); err != nil {
		return nil, err
	}

	items := make([]Response, 0, len(budgets))
	for i := range budgets {
		items = append(items, toResponse(&budgets[i], spent[budgets[i].CategoryID]))
	}
	return items, nil
}

func (s *service) Create(ctx context.Context, userID bson.ObjectID, req CreateRequest) (*Response, error) {
	categoryID, err := objectid.Parse(req.CategoryID, "categoryId")
	if err != nil {
		return nil, err
	}
	cat, err := s.categories.Get(ctx, userID, categoryID)
	if err != nil {
		return nil, err
	}
	if cat.Type != category.TypeExpense {
		return nil, apperror.Validation("budget.expense_only")
	}

	now := time.Now().UTC()
	b := &Budget{
		ID:         bson.NewObjectID(),
		UserID:     userID,
		CategoryID: categoryID,
		Month:      req.Month,
		Amount:     req.Amount,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := s.repo.Create(ctx, b); err != nil {
		return nil, err
	}
	return s.withSpending(ctx, b)
}

func (s *service) Update(ctx context.Context, userID, id bson.ObjectID, req UpdateRequest) (*Response, error) {
	b, err := s.repo.FindByID(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	b.Amount = req.Amount
	b.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(ctx, b); err != nil {
		return nil, err
	}
	return s.withSpending(ctx, b)
}

func (s *service) Delete(ctx context.Context, userID, id bson.ObjectID) error {
	return s.repo.Delete(ctx, userID, id)
}

func (s *service) withSpending(ctx context.Context, b *Budget) (*Response, error) {
	spent, err := s.spentInMonth(ctx, b.UserID, b.Month)
	if err != nil {
		return nil, err
	}
	res := toResponse(b, spent[b.CategoryID])
	return &res, nil
}

func (s *service) spentInMonth(ctx context.Context, userID bson.ObjectID, month string) (map[bson.ObjectID]int64, error) {
	from, to, err := dateutil.MonthRange(month)
	if err != nil {
		return nil, err
	}
	return s.spending.SpentByCategory(ctx, userID, from, to)
}
