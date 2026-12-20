package orders

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	amqp "github.com/rabbitmq/amqp091-go"

	"vyshmarket/internal/broker"
)

type paymentResult struct {
	OrderID string `json:"order_id"`
	Success *bool  `json:"success"`
}

func RunPaymentResults(ctx context.Context, db *pgxpool.Pool, amqpURL string) {
	for ctx.Err() == nil {
		err := consumePaymentResults(ctx, db, amqpURL)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			log.Printf("orders payment results: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}

func consumePaymentResults(ctx context.Context, db *pgxpool.Pool, amqpURL string) error {
	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		return fmt.Errorf("connect to RabbitMQ: %w", err)
	}
	defer conn.Close()
	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("open RabbitMQ channel: %w", err)
	}
	defer ch.Close()
	queue, err := ch.QueueDeclare(broker.PaymentResultQueue, true, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("declare payment queue: %w", err)
	}
	if err := ch.Qos(1, 0, false); err != nil {
		return fmt.Errorf("set payment prefetch: %w", err)
	}
	const autoAck = false
	deliveries, err := ch.ConsumeWithContext(ctx, queue.Name, "", autoAck, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("consume payment results: %w", err)
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case delivery, ok := <-deliveries:
			if !ok {
				return errors.New("payment deliveries closed")
			}
			if err := applyPaymentResult(ctx, db, delivery); err != nil {
				return err
			}
		}
	}
}

func applyPaymentResult(ctx context.Context, db *pgxpool.Pool, delivery amqp.Delivery) error {
	var result paymentResult
	if err := json.Unmarshal(delivery.Body, &result); err != nil ||
		strings.TrimSpace(result.OrderID) == "" ||
		result.Success == nil {
		log.Printf("reject invalid payment result %q", delivery.MessageId)
		return delivery.Reject(false)
	}
	status := "CANCELLED"
	if *result.Success {
		status = "FINISHED"
	}
	attempt, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err := db.Exec(attempt, `
		UPDATE orders
		SET status = $2
		WHERE id = $1 AND status = 'NEW'
	`, result.OrderID, status)
	if err != nil {
		return fmt.Errorf("update status for order %q: %w", result.OrderID, err)
	}
	return delivery.Ack(false)
}
