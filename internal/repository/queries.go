package repository

import (
	"context"
	"database/sql"
	"encoding/json"

	"gophermart/internal/model"
)

// Balance returns current and spent points for one account.
func (p *Store) Balance(ctx context.Context, id int64) (model.Balance, error) {
	var b model.Balance
	err := p.db.QueryRowContext(ctx, "SELECT balance,withdrawn FROM gm_users WHERE id=$1", id).Scan(&b.Current, &b.Withdrawn)
	return b, err
}

// Orders returns the caller's uploads, newest first.
func (p *Store) Orders(ctx context.Context, id int64) ([]model.Order, error) {
	rows, err := p.db.QueryContext(ctx, "SELECT number,status,accrual,uploaded_at FROM gm_orders WHERE owner=$1 ORDER BY uploaded_at DESC", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []model.Order
	for rows.Next() {
		var o model.Order
		var amount sql.NullString
		if err := rows.Scan(&o.Number, &o.Status, &amount, &o.UploadedAt); err != nil {
			return nil, err
		}
		o.Accrual = json.Number(amount.String)
		list = append(list, o)
	}
	return list, rows.Err()
}

// Withdrawals returns completed debits, newest first.
func (p *Store) Withdrawals(ctx context.Context, id int64) ([]model.Withdrawal, error) {
	rows, err := p.db.QueryContext(ctx, "SELECT number,amount,processed_at FROM gm_withdrawals WHERE owner=$1 ORDER BY processed_at DESC", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []model.Withdrawal
	for rows.Next() {
		var w model.Withdrawal
		if err := rows.Scan(&w.Order, &w.Sum, &w.ProcessedAt); err != nil {
			return nil, err
		}
		list = append(list, w)
	}
	return list, rows.Err()
}
