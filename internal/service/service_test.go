package service

import (
	"context"
	"encoding/json"
	"testing"

	"gophermart/internal/model"
)

type memory struct {
	Repository
	hash, order string
	sum         json.Number
}

func (m *memory) Register(_ context.Context, _, hash string) (int64, error) {
	m.hash = hash
	return 5, nil
}
func (m *memory) Credentials(_ context.Context, login string) (int64, string, error) {
	if login != "alice" {
		return 0, "", model.ErrUnauthorized
	}
	return 5, m.hash, nil
}
func (m *memory) Upload(_ context.Context, _ int64, n string) error { m.order = n; return nil }
func (m *memory) Withdraw(_ context.Context, _ int64, _ string, n json.Number) error {
	m.sum = n
	return nil
}

func TestAccounts(t *testing.T) {
	m := &memory{}
	s := New(m)
	ctx := t.Context()
	if _, err := s.Register(ctx, " ", "pass"); err != model.ErrInput {
		t.Fatal(err)
	}
	id, err := s.Register(ctx, "alice", "pass")
	if err != nil || id != 5 || m.hash == "pass" {
		t.Fatal(id, err)
	}
	for _, tc := range []struct {
		login, password string
		want            error
	}{
		{"alice", "pass", nil}, {"alice", "", model.ErrInput}, {"bob", "pass", model.ErrUnauthorized}, {"alice", "bad", model.ErrUnauthorized},
	} {
		if _, err := s.Login(ctx, tc.login, tc.password); err != tc.want {
			t.Error(err)
		}
	}
}

func TestPayments(t *testing.T) {
	m := &memory{}
	s := New(m)
	ctx := t.Context()
	for n, want := range map[string]error{"": model.ErrInput, "19": model.ErrOrder, "0018": nil} {
		if err := s.Upload(ctx, 5, n); err != want {
			t.Error(n, err)
		}
	}
	if m.order != "0018" {
		t.Fatal(m.order)
	}
	for _, sum := range []json.Number{"0", "-0.1", ""} {
		if err := s.Withdraw(ctx, 5, "18", sum); err != model.ErrInput {
			t.Error(err)
		}
	}
	if err := s.Withdraw(ctx, 5, "19", "1"); err != model.ErrOrder {
		t.Fatal(err)
	}
	if m.sum != "" {
		t.Fatal("invalid debit reached storage")
	}
	if err := s.Withdraw(ctx, 5, "18", "0.01"); err != nil || m.sum != "0.01" {
		t.Fatal(err, m.sum)
	}
}
