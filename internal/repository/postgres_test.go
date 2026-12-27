package repository

import (
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"gophermart/internal/model"
)

func testStore(t *testing.T) *Store {
	t.Helper()
	dsn := os.Getenv("GOPHERMART_TEST_DSN")
	if dsn == "" {
		t.Skip("requires GOPHERMART_TEST_DSN")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	admin := db
	t.Cleanup(func() { admin.Close() })
	name := fmt.Sprintf("gm_test_%d", time.Now().UnixNano())
	if _, err := admin.Exec("CREATE SCHEMA " + name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec("DROP SCHEMA " + name + " CASCADE"); err != nil {
			t.Error(err)
		}
	})
	if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") {
		u, err := url.Parse(dsn)
		if err != nil {
			t.Fatal(err)
		}
		q := u.Query()
		q.Set("search_path", name)
		u.RawQuery = q.Encode()
		dsn = u.String()
	} else {
		dsn += " search_path=" + name
	}
	pool, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close() })
	p, err := New(t.Context(), pool)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPostgres(t *testing.T) {
	p := testStore(t)

	ctx := t.Context()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}

	id, err := p.Register(ctx, "alice", "hash")
	check(err)
	_, err = p.Register(ctx, "alice", "hash")
	if err != model.ErrConflict {
		t.Fatal(err)
	}
	other, err := p.Register(ctx, "bob", "hash")
	check(err)
	uid, h, err := p.Credentials(ctx, "alice")
	if err != nil || uid != id || h != "hash" {
		t.Fatal(uid, h, err)
	}
	check(p.Upload(ctx, id, "18"))
	if p.Upload(ctx, id, "18") != model.ErrDuplicate || p.Upload(ctx, other, "18") != model.ErrConflict {
		t.Fatal("ownership")
	}
	n, err := p.Next(ctx)
	check(err)
	if n != "18" {
		t.Fatal(n)
	}
	check(p.Apply(ctx, model.Result{Order: n, Status: "PROCESSING"}))
	for range 2 {
		check(p.Apply(ctx, model.Result{Order: n, Status: "PROCESSED", Accrual: "10.5"}))
	}
	ch := make(chan error, 2)
	for range 2 {
		go func() { ch <- p.Withdraw(ctx, id, "26", "7.2") }()
	}
	a, b := <-ch, <-ch
	if !(a == nil && b == model.ErrInsufficient || b == nil && a == model.ErrInsufficient) {
		t.Fatal(a, b)
	}
	balance, err := p.Balance(ctx, id)
	check(err)
	if balance.Current != "3.3" || balance.Withdrawn != "7.2" {
		t.Fatal(balance)
	}
	orders, err := p.Orders(ctx, id)
	check(err)
	history, err := p.Withdrawals(ctx, id)
	check(err)
	if len(orders) != 1 || orders[0].Accrual != "10.5" || len(history) != 1 || history[0].Sum != "7.2" {
		t.Fatal(orders, history)
	}
	orders, err = p.Orders(ctx, other)
	check(err)
	history, err = p.Withdrawals(ctx, other)
	check(err)
	if len(orders)+len(history) != 0 {
		t.Fatal("cross-account leak")
	}
}
