package worker

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"gophermart/internal/accrual"
	"gophermart/internal/model"
)

type fake struct {
	r    model.Result
	idle bool
}

func (f *fake) Next(context.Context) (string, error) {
	if f.idle {
		return "", nil
	}
	return "18", nil
}
func (f *fake) Apply(_ context.Context, r model.Result) error { f.r = r; return nil }

type transport func(*http.Request) (*http.Response, error)

// RoundTrip returns the response scripted by the test.
func (fn transport) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }

func TestWorker(t *testing.T) {
	for _, tc := range []struct {
		code         int
		body, status string
		delay        time.Duration
		fail         bool
	}{
		{200, `{"order":"18","status":"REGISTERED"}`, "PROCESSING", 0, false},
		{200, `{"order":"18","status":"PROCESSED","accrual":5.5}`, "PROCESSED", 0, false},
		{200, `{"order":"18","status":"INVALID"}`, "INVALID", 0, false},
		{200, `{"order":"19"}`, "", 0, true},
		{200, `{"order":"18"}`, "", 0, true},
		{200, "bad", "", 0, true},
		{204, "", "", 0, false}, {429, "", "", 7 * time.Second, false}, {500, "", "", 0, true},
	} {
		f := &fake{}
		c := &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
			if r.URL.Path != "/api/orders/18" {
				t.Fatal(r.URL)
			}
			return &http.Response{StatusCode: tc.code, Header: http.Header{"Retry-After": {"7"}}, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
		})}
		d, err := New(f, accrual.New(c, "http://test")).step(t.Context())
		if (err != nil) != tc.fail || d != tc.delay || f.r.Status != tc.status {
			t.Error(tc, d, err, f.r)
		}
	}
	f := &fake{idle: true}
	if d, e := (&Worker{db: f}).step(t.Context()); d <= 0 || e != nil {
		t.Fatal(d, e)
	}
}

func TestWorkerStop(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	w := Worker{db: &fake{idle: true}}
	done := make(chan struct{})
	go func() { w.Run(ctx); close(done) }()
	time.Sleep(10 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("worker stuck")
	}
}
