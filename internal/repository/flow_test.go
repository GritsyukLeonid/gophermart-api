package repository

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gophermart/internal/accrual"
	"gophermart/internal/handlers"
	"gophermart/internal/model"
	"gophermart/internal/service"
	"gophermart/internal/worker"
)

func TestHTTPFlow(t *testing.T) {
	p := testStore(t)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/orders/0018" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		io.WriteString(w, `{"order":"0018","status":"PROCESSED","accrual":5.75}`)
	}))
	defer upstream.Close()
	api := httptest.NewServer(handlers.New(service.New(p), []byte("test")))
	defer api.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	defer cancel()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	c := &http.Client{Jar: jar}
	call := func(path, body string, want int, out any) {
		t.Helper()
		method := "GET"
		if body != "" {
			method = "POST"
		}
		r, err := http.NewRequestWithContext(ctx, method, api.URL+"/api/user/"+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if body != "" {
			r.Header.Set("Content-Type", "application/json")
			if path == "orders" {
				r.Header.Set("Content-Type", "text/plain")
			}
		}
		resp, err := c.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != want {
			t.Fatalf("%s got %d want %d", path, resp.StatusCode, want)
		}
		if out != nil {
			if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
				t.Fatal(err)
			}
		}
	}
	call("register", `{"login":"test","password":"pass"}`, 200, nil)
	call("orders", "0018", 202, nil)
	call("orders", "0018", 200, nil)
	var orders []model.Order
	call("orders", "", 200, &orders)
	if len(orders) != 1 || orders[0].Status != "NEW" || orders[0].Accrual != "" || orders[0].UploadedAt.IsZero() {
		t.Fatal(orders)
	}
	done := make(chan struct{})
	go func() { defer close(done); worker.New(p, accrual.New(upstream.Client(), upstream.URL)).Run(ctx) }()
	defer func() { cancel(); <-done }()
	var b model.Balance
	for b.Current != "5.75" {
		call("balance", "", 200, &b)
		if b.Current != "5.75" {
			time.Sleep(25 * time.Millisecond)
		}
	}
	call("balance/withdraw", `{"order":"26","sum":1.25}`, 200, nil)
	call("balance", "", 200, &b)
	if b.Current != "4.50" || b.Withdrawn != "1.25" {
		t.Fatal(b)
	}
	var history []model.Withdrawal
	call("withdrawals", "", 200, &history)
	if len(history) != 1 || history[0].Order != "26" || history[0].ProcessedAt.IsZero() {
		t.Fatal(history)
	}
}
