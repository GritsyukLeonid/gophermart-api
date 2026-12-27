// Package model defines loyalty records and errors shared by the API and storage.
package model

import (
	"encoding/json"
	"errors"
	"time"
)

var (
	// ErrConflict indicates a taken login or an order owned by another user.
	ErrConflict = errors.New("already taken")
	// ErrDuplicate indicates an order already registered by the caller.
	ErrDuplicate = errors.New("already uploaded")
	// ErrInsufficient indicates that a debit exceeds the available balance.
	ErrInsufficient = errors.New("insufficient points")
	// ErrUnauthorized hides whether the login or password was incorrect.
	ErrUnauthorized = errors.New("invalid credentials")
	// ErrInput identifies invalid request fields.
	ErrInput = errors.New("invalid input")
	// ErrOrder identifies a failed order number check.
	ErrOrder = errors.New("invalid order number")
)

// Order describes an upload. A missing accrual differs from zero points.
type Order struct {
	Number     string      `json:"number"`
	Status     string      `json:"status"`
	Accrual    json.Number `json:"accrual,omitempty"`
	UploadedAt time.Time   `json:"uploaded_at"`
}

// Withdrawal records a completed debit against a purchase.
type Withdrawal struct {
	Order       string      `json:"order"`
	Sum         json.Number `json:"sum"`
	ProcessedAt time.Time   `json:"processed_at"`
}

// Balance holds spendable points and lifetime debits as exact decimals.
type Balance struct {
	Current   json.Number `json:"current"`
	Withdrawn json.Number `json:"withdrawn"`
}

// Result is an accrual update for one order.
type Result struct {
	Order   string      `json:"order"`
	Status  string      `json:"status"`
	Accrual json.Number `json:"accrual,omitempty"`
}
