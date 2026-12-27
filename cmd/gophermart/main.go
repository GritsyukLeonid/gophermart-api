// Command gophermart serves the loyalty API and polls the accrual service.
package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gophermart/internal/accrual"
	"gophermart/internal/config"
	"gophermart/internal/handlers"
	"gophermart/internal/repository"
	"gophermart/internal/service"
	"gophermart/internal/worker"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	addr, dsn, url := config.Load(os.Args[1:])
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(20)
	p, err := repository.New(ctx, db)
	if err != nil {
		return err
	}

	key := make([]byte, 32)
	rand.Read(key)
	srv := http.Server{Addr: addr, Handler: handlers.New(service.New(p), key), ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: time.Minute}
	done := make(chan struct{})
	go func() {
		defer close(done)
		client := accrual.New(&http.Client{Timeout: 5 * time.Second}, url)
		worker.New(p, client).Run(ctx)
	}()
	errs := make(chan error, 1)
	go func() { errs <- srv.ListenAndServe() }()
	select {
	case err = <-errs:
		stop()
	case <-ctx.Done():
		timeout, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err = srv.Shutdown(timeout)
	}
	<-done
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
