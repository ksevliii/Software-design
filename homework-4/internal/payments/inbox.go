package payments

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

type paymentRequest struct {
	OrderID string `json:"order_id"`
	UserID  string `json:"user_id"`
	Amount  int64  `json:"amount"`
}

func RunInbox(ctx context.Context, db *pgxpool.Pool, amqpURL string) {
	for ctx.Err() == nil {
		err := consumePayments(ctx, db, amqpURL)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			log.Printf("payments inbox: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}

func consumePayments(ctx context.Context, db *pgxpool.Pool, amqpURL string) error {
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
	queue, err := ch.QueueDeclare(broker.PaymentRequestedQueue, true, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("declare payment queue: %w", err)
	}
	if err := ch.Qos(1, 0, false); err != nil {
		return fmt.Errorf("set payment prefetch: %w", err)
	}
	const autoAck = false
	deliveries, err := ch.ConsumeWithContext(ctx, queue.Name, "", autoAck, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("consume payment requests: %w", err)
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case delivery, ok := <-deliveries:
			if !ok {
				return errors.New("payment deliveries closed")
			}
			if err := saveDelivery(ctx, db, delivery); err != nil {
				return err
			}
		}
	}
}

func saveDelivery(ctx context.Context, db *pgxpool.Pool, delivery amqp.Delivery) error {
	var request paymentRequest
	if err := json.Unmarshal(delivery.Body, &request); err != nil ||
		strings.TrimSpace(delivery.MessageId) == "" ||
		strings.TrimSpace(request.OrderID) == "" ||
		strings.TrimSpace(request.UserID) == "" ||
		request.Amount <= 0 {
		log.Printf("reject invalid payment message %q", delivery.MessageId)
		return delivery.Reject(false)
	}
	attempt, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err := db.Exec(attempt, `
		INSERT INTO inbox (message_id, order_id, user_id, amount)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (message_id) DO NOTHING
	`, delivery.MessageId, request.OrderID, request.UserID, request.Amount)
	if err != nil {
		return fmt.Errorf("save payment message %q: %w", delivery.MessageId, err)
	}
	return delivery.Ack(false)
}
