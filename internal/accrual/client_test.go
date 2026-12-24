package accrual

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type response struct {
	code        int
	body, retry string
}

// RoundTrip simulates the upstream response without a network socket.
func (r response) RoundTrip(*http.Request) (*http.Response, error) {
	if r.code == 0 {
		return nil, errors.New("offline")
	}
	return &http.Response{StatusCode: r.code, Header: http.Header{"Retry-After": {r.retry}}, Body: io.NopCloser(strings.NewReader(r.body))}, nil
}

func TestLookup(t *testing.T) {
	for _, tc := range []struct {
		response
		status string
		delay  time.Duration
		fail   bool
	}{
		{response{200, `{"order":"18","status":"INVALID","accrual":5}`, ""}, "INVALID", 0, false},
		{response{200, `{"order":"18","status":"PROCESSED"}`, ""}, "PROCESSED", 0, false},
		{response{200, `{"order":"18","status":"REGISTERED"}`, ""}, "PROCESSING", 0, false},
		{response{200, `{"order":"18","status":"OTHER"}`, ""}, "", 0, true},
		{response{200, `{"order":"19"}`, ""}, "", 0, true},
		{response{200, "bad", ""}, "", 0, true},
		{response{204, "", ""}, "", 0, false},
		{response{429, "", "12"}, "", 12 * time.Second, false},
		{response{429, "", "?"}, "", time.Minute, false},
		{response{500, "", ""}, "", 0, true},
		{response{}, "", 0, true},
	} {
		c := New(&http.Client{Transport: tc.response}, "http://example.org")
		r, d, err := c.Lookup(t.Context(), "18")
		if r.Status != tc.status || r.Accrual != "" || d != tc.delay || (err != nil) != tc.fail {
			t.Error(tc, r, d, err)
		}
	}
}
