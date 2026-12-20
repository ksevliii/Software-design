package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"vyshmarket/internal/broker"
	"vyshmarket/internal/orders"
	"vyshmarket/internal/outbox"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return fmt.Errorf("configure database pool: %w", err)
	}
	defer db.Close()
	if err := orders.InitSchema(ctx, db); err != nil {
		return err
	}
	cancel()
	amqpURL := os.Getenv("AMQP_URL")
	if amqpURL == "" {
		return errors.New("AMQP_URL is required")
	}
	workerCtx, stopWorker := context.WithCancel(context.Background())
	defer stopWorker()
	go outbox.RunOutbox(workerCtx, db, amqpURL, broker.PaymentRequestedQueue)
	go orders.RunPaymentResults(workerCtx, db, amqpURL)
	server := &http.Server{
		Addr:              ":8095",
		Handler:           orders.NewHandler(db),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Orders listens on %s", server.Addr)
	return server.ListenAndServe()
}
