package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

func (h handler) upload(w http.ResponseWriter, r *http.Request, id int64) {
	b, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	respond(w, h.service.Upload(r.Context(), id, strings.TrimSpace(string(b))), http.StatusAccepted)
}

func (h handler) withdraw(w http.ResponseWriter, r *http.Request, id int64) {
	var input struct {
		Order string
		Sum   json.RawMessage
	}
	if !decode(r, &input) || len(input.Sum) == 0 || input.Sum[0] == '"' {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	var sum json.Number
	if json.Unmarshal(input.Sum, &sum) != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	respond(w, h.service.Withdraw(r.Context(), id, input.Order, sum), http.StatusOK)
}

func (h handler) orders(w http.ResponseWriter, r *http.Request, id int64) {
	list, err := h.service.Orders(r.Context(), id)
	write(w, r, list, len(list) == 0, err)
}

func (h handler) withdrawals(w http.ResponseWriter, r *http.Request, id int64) {
	list, err := h.service.Withdrawals(r.Context(), id)
	write(w, r, list, len(list) == 0, err)
}

func (h handler) balance(w http.ResponseWriter, r *http.Request, id int64) {
	balance, err := h.service.Balance(r.Context(), id)
	write(w, r, balance, false, err)
}
