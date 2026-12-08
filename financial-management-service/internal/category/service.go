package category

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"go.mongodb.org/mongo-driver/v2/bson"

	"financial-management-service/internal/platform/apperror"
	"financial-management-service/internal/platform/i18n"
)

const (
	defaultIcon  = "label"
	defaultColor = "#5F6B73"
)

type TransactionCounter interface {
	CountByCategory(ctx context.Context, userID, categoryID bson.ObjectID) (int64, error)
}

type BudgetCleaner interface {
	DeleteByCategory(ctx context.Context, userID, categoryID bson.ObjectID) error
}

type Service interface {
	List(ctx context.Context, userID bson.ObjectID, categoryType string) ([]Response, error)
	Get(ctx context.Context, userID, id bson.ObjectID) (*Response, error)
	Create(ctx context.Context, userID bson.ObjectID, req CreateRequest) (*Response, error)
	Update(ctx context.Context, userID, id bson.ObjectID, req UpdateRequest) (*Response, error)
	Delete(ctx context.Context, userID, id bson.ObjectID) error
	SeedDefaults(ctx context.Context, userID bson.ObjectID) error
}

type service struct {
	repo         Repository
	transactions TransactionCounter
	budgets      BudgetCleaner
}

func NewService(repo Repository, transactions TransactionCounter, budgets BudgetCleaner) Service {
	return &service{repo: repo, transactions: transactions, budgets: budgets}
}

func (s *service) List(ctx context.Context, userID bson.ObjectID, categoryType string) ([]Response, error) {
	categories, err := s.repo.List(ctx, userID, categoryType)
	if err != nil {
		return nil, err
	}
	lang := i18n.FromContext(ctx)
	items := make([]Response, 0, len(categories))
	for i := range categories {
		items = append(items, toResponse(&categories[i], lang))
	}
	return items, nil
}

func (s *service) Get(ctx context.Context, userID, id bson.ObjectID) (*Response, error) {
	c, err := s.repo.FindByID(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	res := toResponse(c, i18n.FromContext(ctx))
	return &res, nil
}

func (s *service) Create(ctx context.Context, userID bson.ObjectID, req CreateRequest) (*Response, error) {
	names, err := cleanNames(req.Names)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	c := &Category{
		ID:        bson.NewObjectID(),
		UserID:    userID,
		Name:      primaryName(names),
		Names:     names,
		Type:      req.Type,
		Icon:      valueOr(req.Icon, defaultIcon),
		Color:     valueOr(req.Color, defaultColor),
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.repo.Create(ctx, c); err != nil {
		return nil, err
	}
	res := toResponse(c, i18n.FromContext(ctx))
	return &res, nil
}

func (s *service) Update(ctx context.Context, userID, id bson.ObjectID, req UpdateRequest) (*Response, error) {
	names, err := cleanNames(req.Names)
	if err != nil {
		return nil, err
	}
	c, err := s.repo.FindByID(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	if !c.matchesDefault(names) {
		c.rename(names)
	}
	c.Icon = valueOr(req.Icon, c.Icon)
	c.Color = valueOr(req.Color, c.Color)
	c.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(ctx, c); err != nil {
		return nil, err
	}
	res := toResponse(c, i18n.FromContext(ctx))
	return &res, nil
}

func (s *service) Delete(ctx context.Context, userID, id bson.ObjectID) error {
	if _, err := s.repo.FindByID(ctx, userID, id); err != nil {
		return err
	}

	used, err := s.transactions.CountByCategory(ctx, userID, id)
	if err != nil {
		return err
	}
	if used > 0 {
		return apperror.Conflict("category.in_use").With("count", used)
	}

	if err := s.budgets.DeleteByCategory(ctx, userID, id); err != nil {
		return err
	}
	return s.repo.Delete(ctx, userID, id)
}

func (s *service) SeedDefaults(ctx context.Context, userID bson.ObjectID) error {
	now := time.Now().UTC()
	categories := make([]Category, 0, len(defaultCategories))
	for _, d := range defaultCategories {
		categories = append(categories, Category{
			ID:        bson.NewObjectID(),
			UserID:    userID,
			Name:      defaultName(d.Key, i18n.Default),
			Key:       d.Key,
			Type:      d.Type,
			Icon:      d.Icon,
			Color:     d.Color,
			CreatedAt: now,
			UpdatedAt: now,
		})
	}
	return s.repo.CreateMany(ctx, categories)
}

func cleanNames(input map[string]string) (map[string]string, error) {
	names := map[string]string{}
	for lang, name := range input {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if !i18n.Supported(lang) {
			return nil, apperror.Validation("category.name_language").With("lang", lang)
		}
		if utf8.RuneCountInString(name) > maxNameLength {
			return nil, apperror.Validation("category.name_too_long").With("max", maxNameLength)
		}
		names[lang] = name
	}
	if len(names) == 0 {
		return nil, apperror.Validation("category.name_required")
	}
	return names, nil
}

func valueOr(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
