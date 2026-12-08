package auth

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"golang.org/x/crypto/bcrypt"

	"financial-management-service/internal/platform/apperror"
	"financial-management-service/internal/platform/token"
)

type CategorySeeder interface {
	SeedDefaults(ctx context.Context, userID bson.ObjectID) error
}

type Service interface {
	Register(ctx context.Context, req RegisterRequest) (*AuthResponse, error)
	Login(ctx context.Context, req LoginRequest) (*AuthResponse, error)
	Me(ctx context.Context, userID bson.ObjectID) (*UserResponse, error)
}

type service struct {
	repo       Repository
	tokens     *token.Manager
	categories CategorySeeder
}

func NewService(repo Repository, tokens *token.Manager, categories CategorySeeder) Service {
	return &service{repo: repo, tokens: tokens, categories: categories}
}

func (s *service) Register(ctx context.Context, req RegisterRequest) (*AuthResponse, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	now := time.Now().UTC()
	u := &User{
		ID:           bson.NewObjectID(),
		Email:        normalizeEmail(req.Email),
		PasswordHash: string(hash),
		Name:         strings.TrimSpace(req.Name),
		Currency:     strings.ToUpper(req.Currency),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.repo.Create(ctx, u); err != nil {
		return nil, err
	}

	if err := s.categories.SeedDefaults(ctx, u.ID); err != nil {
		slog.ErrorContext(ctx, "seed default categories", "userId", u.ID.Hex(), "error", err)
	}

	return s.issueToken(u)
}

func (s *service) Login(ctx context.Context, req LoginRequest) (*AuthResponse, error) {
	invalid := apperror.Unauthorized("auth.invalid_credentials")

	u, err := s.repo.FindByEmail(ctx, normalizeEmail(req.Email))
	if apperror.IsNotFound(err) {
		return nil, invalid
	}
	if err != nil {
		return nil, err
	}

	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)) != nil {
		return nil, invalid
	}
	return s.issueToken(u)
}

func (s *service) Me(ctx context.Context, userID bson.ObjectID) (*UserResponse, error) {
	u, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	res := toUserResponse(u)
	return &res, nil
}

func (s *service) issueToken(u *User) (*AuthResponse, error) {
	signed, expiresAt, err := s.tokens.Generate(u.ID.Hex())
	if err != nil {
		return nil, err
	}
	return &AuthResponse{Token: signed, ExpiresAt: expiresAt, User: toUserResponse(u)}, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
