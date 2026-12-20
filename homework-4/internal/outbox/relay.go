package outbox

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	amqp "github.com/rabbitmq/amqp091-go"

	"vyshmarket/internal/broker"
)

func PublishNext(ctx context.Context, db *pgxpool.Pool, conn *amqp.Connection, queue string) (bool, error) {
	var id string
	var payload []byte
	err := db.QueryRow(ctx, `
		SELECT id, payload
		FROM outbox
		WHERE published_at IS NULL
		ORDER BY created_at, id
		LIMIT 1
	`).Scan(&id, &payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read orders outbox: %w", err)
	}
	if err := broker.Publish(ctx, conn, queue, id, payload); err != nil {
		return false, err
	}
	_, err = db.Exec(ctx, `
		UPDATE outbox
		SET published_at = now()
		WHERE id = $1 AND published_at IS NULL
	`, id)
	if err != nil {
		return false, fmt.Errorf("mark outbox message %q as published: %w", id, err)
	}
	return true, nil
}

func RunOutbox(ctx context.Context, db *pgxpool.Pool, amqpURL, queue string) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for ctx.Err() == nil {
		if err := publishPending(ctx, db, amqpURL, queue, ticker.C); err != nil && ctx.Err() == nil {
			log.Printf("orders outbox: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func publishPending(ctx context.Context, db *pgxpool.Pool, amqpURL, queue string, ticks <-chan time.Time) error {
	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		return fmt.Errorf("connect to RabbitMQ: %w", err)
	}
	defer conn.Close()
	for ctx.Err() == nil {
		attempt, cancel := context.WithTimeout(ctx, 5*time.Second)
		published, err := PublishNext(attempt, db, conn, queue)
		cancel()
		if err != nil {
			return err
		}
		if published {
			continue
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticks:
		}
	}
	return nil
}
