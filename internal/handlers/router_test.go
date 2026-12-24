package handlers

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gophermart/internal/model"
	"gophermart/internal/service"
)

type fake struct {
	hash string
	err  error
	data []model.Withdrawal
}

func (f *fake) Register(_ context.Context, _, hash string) (int64, error) {
	f.hash = hash
	return 1, f.err
}
func (f *fake) Credentials(context.Context, string) (int64, string, error)     { return 1, f.hash, f.err }
func (f *fake) Upload(context.Context, int64, string) error                    { return f.err }
func (f *fake) Orders(context.Context, int64) ([]model.Order, error)           { return nil, f.err }
func (f *fake) Withdrawals(context.Context, int64) ([]model.Withdrawal, error) { return f.data, f.err }
func (f *fake) Balance(context.Context, int64) (model.Balance, error) {
	return model.Balance{Current: "0", Withdrawn: "0"}, f.err
}
func (f *fake) Withdraw(context.Context, int64, string, json.Number) error { return f.err }

func TestAPI(t *testing.T) {
	f := &fake{}
	h := New(service.New(f), []byte("test"))
	var cookie *http.Cookie
	call := func(method, path, body string, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, "/api/user/"+path, strings.NewReader(body))
		if cookie != nil {
			req.AddCookie(cookie)
		}
		req.Header.Set("Accept-Encoding", "gzip")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s %s got %d want %d", method, path, w.Code, want)
		}
		return w
	}
	call("GET", "orders", "", 401)
	call("POST", "login", "{}", 400)
	call("POST", "register", "{", 400)
	auth := `{"login":"a","password":"b"}`
	cookie = call("POST", "register", auth, 200).Result().Cookies()[0]
	call("GET", "orders", "", 204)
	call("POST", "login", auth, 200)
	call("POST", "login", `{"login":"a","password":"x"}`, 401)
	f.err = model.ErrConflict
	call("POST", "register", auth, 409)
	call("POST", "orders", "12345678903", 409)
	f.err = model.ErrDuplicate
	call("POST", "orders", "18", 200)
	f.err = nil
	call("POST", "orders", "18", 202)
	call("POST", "orders", "", 400)
	call("POST", "orders", "19", 422)
	call("POST", "orders", "a", 422)
	const debit = "balance/withdraw"
	call("POST", debit, `{"order":"18","sum":"1"}`, 400)
	call("POST", debit, `{"order":"18","sum":true}`, 400)
	call("GET", "balance", "", 200)
	valid := `{"order":"2377225624","sum":0.5}`
	call("POST", debit, valid, 200)
	call("POST", debit, `{"order":"1","sum":1}`, 422)
	call("POST", debit, `{"order":"18","sum":-1}`, 400)
	f.err = model.ErrInsufficient
	call("POST", debit, valid, 402)
	f.err = errors.New("offline")
	call("GET", "balance", "", 500)
	f.err = nil
	f.data = []model.Withdrawal{{Order: "18", Sum: "1"}}
	z, err := gzip.NewReader(call("GET", "withdrawals", "", 200).Body)
	if err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(z)
	if err != nil || !strings.Contains(string(b), `"sum":1`) {
		t.Fatal(string(b), err)
	}
	cookie.Value += "a"
	call("GET", "balance", "", 401)
}

func TestBadCompression(t *testing.T) {
	req := httptest.NewRequest("POST", "/api/user/register", strings.NewReader("broken"))
	req.Header.Set("Content-Encoding", "gzip")
	w := httptest.NewRecorder()
	New(service.New(&fake{}), nil).ServeHTTP(w, req)
	if w.Code != 400 {
		t.Fatal(w.Code)
	}
}
