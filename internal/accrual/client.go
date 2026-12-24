// Package accrual implements the external rewards protocol.
package accrual

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"gophermart/internal/model"
)

// Client polls one accrual service using a caller-configured HTTP client.
type Client struct {
	client *http.Client
	url    string
}

// New uses the supplied base URL without a trailing slash.
func New(c *http.Client, url string) *Client { return &Client{c, url} }

// Lookup returns a normalized result or an empty result and optional global retry delay.
func (w *Client) Lookup(ctx context.Context, n string) (model.Result, time.Duration, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", w.url+"/api/orders/"+n, nil)
	if err != nil {
		return model.Result{}, 0, err
	}
	resp, err := w.client.Do(req)
	if err != nil {
		return model.Result{}, 0, err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case 204:
		return model.Result{}, 0, nil
	case 429:
		retry := resp.Header.Get("Retry-After")
		if seconds, err := strconv.ParseUint(retry, 10, 32); err == nil {
			return model.Result{}, time.Duration(seconds) * time.Second, nil
		}
		if date, err := http.ParseTime(retry); err == nil {
			return model.Result{}, time.Until(date), nil
		}
		return model.Result{}, time.Minute, nil
	case 200:
		var r model.Result
		if err = json.NewDecoder(resp.Body).Decode(&r); err != nil {
			return model.Result{}, 0, err
		}
		if r.Order != n {
			return model.Result{}, 0, errors.New("accrual order mismatch")
		}
		switch r.Status {
		case "REGISTERED", "PROCESSING":
			r.Status = "PROCESSING"
			r.Accrual = ""
		case "INVALID":
			r.Accrual = ""
		case "PROCESSED":
		default:
			return model.Result{}, 0, errors.New("unknown accrual status")
		}
		return r, 0, nil
	default:
		return model.Result{}, 0, errors.New(resp.Status)
	}
}
