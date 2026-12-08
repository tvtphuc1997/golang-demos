package account

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"financial-management-service/internal/platform/apperror"
)

type TransactionStats interface {
	NetByAccount(ctx context.Context, userID bson.ObjectID) (map[bson.ObjectID]int64, error)
	CountByAccount(ctx context.Context, userID, accountID bson.ObjectID) (int64, error)
}

type Service interface {
	List(ctx context.Context, userID bson.ObjectID) ([]Response, error)
	Create(ctx context.Context, userID bson.ObjectID, req CreateRequest) (*Response, error)
	Update(ctx context.Context, userID, id bson.ObjectID, req UpdateRequest) (*Response, error)
	Delete(ctx context.Context, userID, id bson.ObjectID) error
	EnsureExists(ctx context.Context, userID, id bson.ObjectID) error
}

type service struct {
	repo  Repository
	stats TransactionStats
}

func NewService(repo Repository, stats TransactionStats) Service {
	return &service{repo: repo, stats: stats}
}

func (s *service) List(ctx context.Context, userID bson.ObjectID) ([]Response, error) {
	accounts, err := s.repo.List(ctx, userID)
	if err != nil {
		return nil, err
	}
	net, err := s.stats.NetByAccount(ctx, userID)
	if err != nil {
		return nil, err
	}

	items := make([]Response, 0, len(accounts))
	for i := range accounts {
		items = append(items, toResponse(&accounts[i], net[accounts[i].ID]))
	}
	return items, nil
}

func (s *service) Create(ctx context.Context, userID bson.ObjectID, req CreateRequest) (*Response, error) {
	now := time.Now().UTC()
	a := &Account{
		ID:             bson.NewObjectID(),
		UserID:         userID,
		Name:           req.Name,
		Type:           req.Type,
		OpeningBalance: req.OpeningBalance,
		Color:          valueOr(req.Color, defaultColor),
		Icon:           valueOr(req.Icon, defaultIcons[req.Type]),
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := s.repo.Create(ctx, a); err != nil {
		return nil, err
	}
	res := toResponse(a, 0)
	return &res, nil
}

func (s *service) Update(ctx context.Context, userID, id bson.ObjectID, req UpdateRequest) (*Response, error) {
	a, err := s.repo.FindByID(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	a.Name = req.Name
	a.Type = req.Type
	a.OpeningBalance = req.OpeningBalance
	a.Color = valueOr(req.Color, a.Color)
	a.Icon = valueOr(req.Icon, defaultIcons[req.Type])
	a.Archived = req.Archived
	a.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(ctx, a); err != nil {
		return nil, err
	}

	net, err := s.stats.NetByAccount(ctx, userID)
	if err != nil {
		return nil, err
	}
	res := toResponse(a, net[a.ID])
	return &res, nil
}

func (s *service) Delete(ctx context.Context, userID, id bson.ObjectID) error {
	if _, err := s.repo.FindByID(ctx, userID, id); err != nil {
		return err
	}

	used, err := s.stats.CountByAccount(ctx, userID, id)
	if err != nil {
		return err
	}
	if used > 0 {
		return apperror.Conflict("account.has_transactions").With("count", used)
	}
	return s.repo.Delete(ctx, userID, id)
}

func (s *service) EnsureExists(ctx context.Context, userID, id bson.ObjectID) error {
	_, err := s.repo.FindByID(ctx, userID, id)
	return err
}

func valueOr(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
