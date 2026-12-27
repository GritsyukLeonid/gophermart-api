// Package worker retries pending orders until a terminal status arrives.
package worker

import (
	"context"
	"log"
	"time"

	"gophermart/internal/model"
)

// Queue reserves due orders and applies accrual updates atomically.
type Queue interface {
	Next(context.Context) (string, error)
	Apply(context.Context, model.Result) error
}

// Source looks up an order and may request a pause across all orders.
type Source interface {
	Lookup(context.Context, string) (model.Result, time.Duration, error)
}

// Worker processes the persistent queue sequentially.
type Worker struct {
	db     Queue
	source Source
}

// New connects a queue to an external rewards source.
func New(db Queue, source Source) *Worker { return &Worker{db, source} }

// Run polls until cancellation, respecting throttling and idle delays.
func (w *Worker) Run(ctx context.Context) {
	for ctx.Err() == nil {
		delay, err := w.step(ctx)
		if err != nil && ctx.Err() == nil {
			log.Print(err)
			delay = time.Second
		}
		if delay > 0 {
			select {
			case <-ctx.Done():
				return
			case <-time.After(delay):
			}
		}
	}
}

func (w *Worker) step(ctx context.Context) (time.Duration, error) {
	n, err := w.db.Next(ctx)
	if err != nil {
		return 0, err
	}
	if n == "" {
		return 500 * time.Millisecond, nil
	}
	r, delay, err := w.source.Lookup(ctx, n)
	if err != nil || r.Status == "" {
		return delay, err
	}
	return 0, w.db.Apply(ctx, r)
}
