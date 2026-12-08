package transaction

import (
	"context"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"financial-management-service/internal/category"
	"financial-management-service/internal/platform/dateutil"
	"financial-management-service/internal/platform/objectid"
	"financial-management-service/internal/platform/pagination"
)

type AccountChecker interface {
	EnsureExists(ctx context.Context, userID, accountID bson.ObjectID) error
}

type CategoryFinder interface {
	Get(ctx context.Context, userID, id bson.ObjectID) (*category.Response, error)
}

type Service interface {
	List(ctx context.Context, userID bson.ObjectID, filter ListFilter) ([]Response, pagination.Meta, error)
	Create(ctx context.Context, userID bson.ObjectID, req SaveRequest) (*Response, error)
	Update(ctx context.Context, userID, id bson.ObjectID, req SaveRequest) (*Response, error)
	Delete(ctx context.Context, userID, id bson.ObjectID) error
}

type service struct {
	repo       Repository
	accounts   AccountChecker
	categories CategoryFinder
}

func NewService(repo Repository, accounts AccountChecker, categories CategoryFinder) Service {
	return &service{repo: repo, accounts: accounts, categories: categories}
}

func (s *service) List(ctx context.Context, userID bson.ObjectID, filter ListFilter) ([]Response, pagination.Meta, error) {
	page := filter.Params.Normalize()

	q, err := buildQuery(userID, filter, page)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	transactions, total, err := s.repo.List(ctx, q)
	if err != nil {
		return nil, pagination.Meta{}, err
	}

	items := make([]Response, 0, len(transactions))
	for i := range transactions {
		items = append(items, toResponse(&transactions[i]))
	}
	return items, pagination.NewMeta(page, total), nil
}

func (s *service) Create(ctx context.Context, userID bson.ObjectID, req SaveRequest) (*Response, error) {
	now := time.Now().UTC()
	t := &Transaction{ID: bson.NewObjectID(), UserID: userID, CreatedAt: now}

	if err := s.apply(ctx, t, req); err != nil {
		return nil, err
	}
	if err := s.repo.Create(ctx, t); err != nil {
		return nil, err
	}
	res := toResponse(t)
	return &res, nil
}

func (s *service) Update(ctx context.Context, userID, id bson.ObjectID, req SaveRequest) (*Response, error) {
	t, err := s.repo.FindByID(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	if err := s.apply(ctx, t, req); err != nil {
		return nil, err
	}
	if err := s.repo.Update(ctx, t); err != nil {
		return nil, err
	}
	res := toResponse(t)
	return &res, nil
}

func (s *service) Delete(ctx context.Context, userID, id bson.ObjectID) error {
	return s.repo.Delete(ctx, userID, id)
}

func (s *service) apply(ctx context.Context, t *Transaction, req SaveRequest) error {
	accountID, err := objectid.Parse(req.AccountID, "accountId")
	if err != nil {
		return err
	}
	categoryID, err := objectid.Parse(req.CategoryID, "categoryId")
	if err != nil {
		return err
	}
	date, err := dateutil.ParseDate(req.Date)
	if err != nil {
		return err
	}

	if err := s.accounts.EnsureExists(ctx, t.UserID, accountID); err != nil {
		return err
	}
	cat, err := s.categories.Get(ctx, t.UserID, categoryID)
	if err != nil {
		return err
	}

	t.AccountID = accountID
	t.CategoryID = categoryID
	t.Type = cat.Type
	t.Amount = req.Amount
	t.Date = date
	t.Note = strings.TrimSpace(req.Note)
	t.UpdatedAt = time.Now().UTC()
	return nil
}

func buildQuery(userID bson.ObjectID, f ListFilter, page pagination.Params) (Query, error) {
	q := Query{
		UserID: userID,
		Type:   f.Type,
		Text:   strings.TrimSpace(f.Q),
		Skip:   page.Skip(),
		Limit:  int64(page.Limit),
	}

	if f.AccountID != "" {
		id, err := objectid.Parse(f.AccountID, "accountId")
		if err != nil {
			return Query{}, err
		}
		q.AccountID = &id
	}
	if f.CategoryID != "" {
		id, err := objectid.Parse(f.CategoryID, "categoryId")
		if err != nil {
			return Query{}, err
		}
		q.CategoryID = &id
	}
	if f.From != "" {
		from, err := dateutil.ParseDate(f.From)
		if err != nil {
			return Query{}, err
		}
		q.From = &from
	}
	if f.To != "" {
		to, err := dateutil.ParseDate(f.To)
		if err != nil {
			return Query{}, err
		}
		end := to.AddDate(0, 0, 1)
		q.To = &end
	}
	return q, nil
}
