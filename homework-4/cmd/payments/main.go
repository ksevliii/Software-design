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
	"vyshmarket/internal/outbox"
	"vyshmarket/internal/payments"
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
	if err := payments.InitSchema(ctx, db); err != nil {
		return err
	}
	amqpURL := os.Getenv("AMQP_URL")
	if amqpURL == "" {
		return errors.New("AMQP_URL is required")
	}
	workerCtx, stopWorker := context.WithCancel(context.Background())
	defer stopWorker()
	go payments.RunInbox(workerCtx, db, amqpURL)
	go payments.RunPaymentProcessor(workerCtx, db)
	go outbox.RunOutbox(workerCtx, db, amqpURL, broker.PaymentResultQueue)
	cancel()
	server := &http.Server{
		Addr:              ":8094",
		Handler:           payments.NewHandler(db),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Payments listens on %s", server.Addr)
	return server.ListenAndServe()
}
