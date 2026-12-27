// Package repository persists loyalty data in PostgreSQL.
package repository

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"

	_ "github.com/lib/pq"

	"gophermart/internal/model"
)

//go:embed migrations/001_init.up.sql
var schema string

// Store uses a caller-owned connection pool.
type Store struct{ db *sql.DB }

// New initializes the idempotent schema before accepting requests.
func New(ctx context.Context, db *sql.DB) (*Store, error) {
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

// Register inserts a unique login with its password hash.
func (p *Store) Register(ctx context.Context, login, hash string) (int64, error) {
	var id int64
	err := p.db.QueryRowContext(ctx, "INSERT INTO gm_users(login,hash) VALUES($1,$2) ON CONFLICT DO NOTHING RETURNING id", login, hash).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		err = model.ErrConflict
	}
	return id, err
}

// Credentials looks up the account ID and password hash.
func (p *Store) Credentials(ctx context.Context, login string) (int64, string, error) {
	var id int64
	var hash string
	err := p.db.QueryRowContext(ctx, "SELECT id,hash FROM gm_users WHERE login=$1", login).Scan(&id, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		err = model.ErrUnauthorized
	}
	return id, hash, err
}

// Upload claims an order and distinguishes retries from ownership conflicts.
func (p *Store) Upload(ctx context.Context, id int64, n string) error {
	var owner int64
	err := p.db.QueryRowContext(ctx, "INSERT INTO gm_orders(owner,number) VALUES($1,$2) ON CONFLICT DO NOTHING RETURNING owner", id, n).Scan(&owner)
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if err = p.db.QueryRowContext(ctx, "SELECT owner FROM gm_orders WHERE number=$1", n).Scan(&owner); err != nil {
		return err
	}
	if owner != id {
		return model.ErrConflict
	}
	return model.ErrDuplicate
}

// Withdraw debits points and records the payment atomically.
func (p *Store) Withdraw(ctx context.Context, id int64, n string, sum json.Number) error {
	res, err := p.db.ExecContext(ctx, `WITH debit AS (
 UPDATE gm_users SET balance=balance-$2, withdrawn=withdrawn+$2
 WHERE id=$1 AND balance >= $2 RETURNING id
) INSERT INTO gm_withdrawals(owner,number,amount) SELECT id,$3,$2 FROM debit`, id, sum.String(), n)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err == nil && count == 0 {
		return model.ErrInsufficient
	}
	return err
}

// Next reserves a pending order or returns an empty number when idle.
func (p *Store) Next(ctx context.Context) (string, error) {
	var n string
	err := p.db.QueryRowContext(ctx, `UPDATE gm_orders SET due=now()+interval '3 seconds'
 WHERE number=(SELECT number FROM gm_orders WHERE status IN ('NEW','PROCESSING') AND due<=now() ORDER BY due LIMIT 1 FOR UPDATE SKIP LOCKED)
 RETURNING number`).Scan(&n)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return n, err
}

// Apply credits a completed order at most once.
func (p *Store) Apply(ctx context.Context, r model.Result) error {
	_, err := p.db.ExecContext(ctx, `WITH changed AS (
 UPDATE gm_orders SET status=$2, accrual=NULLIF($3,'')::numeric
 WHERE number=$1 AND status IN ('NEW','PROCESSING') RETURNING owner,accrual
) UPDATE gm_users SET balance=balance+accrual FROM changed WHERE id=owner AND accrual IS NOT NULL`, r.Order, r.Status, r.Accrual.String())
	return err
}
