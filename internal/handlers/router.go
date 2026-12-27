// Package handlers translates HTTP requests and domain errors into API responses.
package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"gophermart/internal/middleware"
	"gophermart/internal/model"
)

// Loyalty is the set of operations exposed to HTTP clients.
type Loyalty interface {
	Register(context.Context, string, string) (int64, error)
	Login(context.Context, string, string) (int64, error)
	Upload(context.Context, int64, string) error
	Withdraw(context.Context, int64, string, json.Number) error
	Orders(context.Context, int64) ([]model.Order, error)
	Balance(context.Context, int64) (model.Balance, error)
	Withdrawals(context.Context, int64) ([]model.Withdrawal, error)
}

type handler struct{ service Loyalty }

// New wires public authentication and protected account endpoints.
func New(s Loyalty, key []byte) http.Handler {
	h := handler{s}
	sessions := middleware.NewSessions(key)
	m := http.NewServeMux()
	m.HandleFunc("POST /api/user/register", auth(sessions, s.Register))
	m.HandleFunc("POST /api/user/login", auth(sessions, s.Login))
	m.HandleFunc("POST /api/user/orders", sessions.Protect(h.upload))
	m.HandleFunc("POST /api/user/balance/withdraw", sessions.Protect(h.withdraw))
	m.HandleFunc("GET /api/user/orders", sessions.Protect(h.orders))
	m.HandleFunc("GET /api/user/withdrawals", sessions.Protect(h.withdrawals))
	m.HandleFunc("GET /api/user/balance", sessions.Protect(h.balance))
	return middleware.Requests(m)
}

func auth(s middleware.Sessions, authenticate func(context.Context, string, string) (int64, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input struct{ Login, Password string }
		if !decode(r, &input) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		id, err := authenticate(r.Context(), input.Login, input.Password)
		if err != nil {
			respond(w, err, http.StatusOK)
			return
		}
		s.Issue(w, r, id)
	}
}

func decode(r *http.Request, v any) bool {
	b, err := io.ReadAll(r.Body)
	return err == nil && json.Unmarshal(b, v) == nil
}

func write(w http.ResponseWriter, r *http.Request, v any, empty bool, err error) {
	if err != nil {
		respond(w, err, http.StatusOK)
		return
	}
	if empty {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	data, err := json.Marshal(v)
	if err != nil {
		respond(w, err, http.StatusOK)
		return
	}
	middleware.WriteJSON(w, r, data)
}

func respond(w http.ResponseWriter, err error, success int) {
	switch {
	case err == nil:
		w.WriteHeader(success)
	case errors.Is(err, model.ErrInput):
		w.WriteHeader(http.StatusBadRequest)
	case errors.Is(err, model.ErrUnauthorized):
		w.WriteHeader(http.StatusUnauthorized)
	case errors.Is(err, model.ErrOrder):
		w.WriteHeader(http.StatusUnprocessableEntity)
	case errors.Is(err, model.ErrConflict):
		w.WriteHeader(http.StatusConflict)
	case errors.Is(err, model.ErrDuplicate):
		w.WriteHeader(http.StatusOK)
	case errors.Is(err, model.ErrInsufficient):
		w.WriteHeader(http.StatusPaymentRequired)
	default:
		slog.Error("request failed", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
	}
}
