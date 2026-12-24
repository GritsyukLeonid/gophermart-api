// Package service validates user actions independently of HTTP and SQL.
package service

import (
	"context"
	"encoding/json"
	"math/big"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"gophermart/internal/luhn"
	"gophermart/internal/model"
)

// Repository provides account operations and atomic writes.
type Repository interface {
	Register(context.Context, string, string) (int64, error)
	Credentials(context.Context, string) (int64, string, error)
	Upload(context.Context, int64, string) error
	Withdraw(context.Context, int64, string, json.Number) error
	Orders(context.Context, int64) ([]model.Order, error)
	Balance(context.Context, int64) (model.Balance, error)
	Withdrawals(context.Context, int64) ([]model.Withdrawal, error)
}

// Service enforces authentication, order and payment rules.
type Service struct{ db Repository }

// New binds the loyalty operations to a repository.
func New(db Repository) *Service { return &Service{db: db} }

func valid(login, password string) bool {
	return strings.TrimSpace(login) != "" && password != "" && len(password) <= 72
}

// Register stores a bcrypt hash and returns the new account ID.
func (s *Service) Register(ctx context.Context, login, password string) (int64, error) {
	if !valid(login, password) {
		return 0, model.ErrInput
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}
	return s.db.Register(ctx, login, string(hash))
}

// Login verifies the supplied password against the stored hash.
func (s *Service) Login(ctx context.Context, login, password string) (int64, error) {
	if !valid(login, password) {
		return 0, model.ErrInput
	}
	id, hash, err := s.db.Credentials(ctx, login)
	if err != nil {
		return 0, err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return 0, model.ErrUnauthorized
	}
	return id, nil
}

// Upload validates a number before reserving it for the user.
func (s *Service) Upload(ctx context.Context, id int64, n string) error {
	if n == "" {
		return model.ErrInput
	}
	if !luhn.Valid(n) {
		return model.ErrOrder
	}
	return s.db.Upload(ctx, id, n)
}

// Withdraw accepts only positive decimal amounts and valid purchase numbers.
func (s *Service) Withdraw(ctx context.Context, id int64, n string, sum json.Number) error {
	amount, ok := new(big.Rat).SetString(sum.String())
	if !ok || amount.Sign() <= 0 {
		return model.ErrInput
	}
	if !luhn.Valid(n) {
		return model.ErrOrder
	}
	return s.db.Withdraw(ctx, id, n, sum)
}

// Orders lists the user's uploads in reverse chronological order.
func (s *Service) Orders(ctx context.Context, id int64) ([]model.Order, error) {
	return s.db.Orders(ctx, id)
}

// Balance returns available points and total debits.
func (s *Service) Balance(ctx context.Context, id int64) (model.Balance, error) {
	return s.db.Balance(ctx, id)
}

// Withdrawals lists the user's payments, newest first.
func (s *Service) Withdrawals(ctx context.Context, id int64) ([]model.Withdrawal, error) {
	return s.db.Withdrawals(ctx, id)
}
