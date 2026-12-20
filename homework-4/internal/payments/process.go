package payments

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type paymentResult struct {
	OrderID string `json:"order_id"`
	Success bool   `json:"success"`
}

func ProcessNext(ctx context.Context, db *pgxpool.Pool) (bool, error) {
	processed := false
	err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		var messageID string
		var request paymentRequest
		err := tx.QueryRow(ctx, `
			SELECT message_id, order_id, user_id, amount
			FROM inbox
			WHERE processed_at IS NULL
			ORDER BY received_at, message_id
			LIMIT 1
			FOR UPDATE SKIP LOCKED
		`).Scan(&messageID, &request.OrderID, &request.UserID, &request.Amount)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read payments inbox: %w", err)
		}
		if err := applyPayment(ctx, tx, request); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			UPDATE inbox SET processed_at = now()
			WHERE message_id = $1
		`, messageID)
		if err != nil {
			return fmt.Errorf("mark payment request as processed: %w", err)
		}
		processed = true
		return nil
	})
	if err != nil {
		return false, fmt.Errorf("process payment: %w", err)
	}
	return processed, nil
}

func applyPayment(ctx context.Context, tx pgx.Tx, request paymentRequest) error {
	claim, err := tx.Exec(ctx, `
		INSERT INTO payments (order_id)
		VALUES ($1)
		ON CONFLICT (order_id) DO NOTHING
	`, request.OrderID)
	if err != nil {
		return fmt.Errorf("register payment: %w", err)
	}
	if claim.RowsAffected() == 0 {
		return nil
	}
	debit, err := tx.Exec(ctx, `
		UPDATE accounts
		SET balance = balance - $2
		WHERE user_id = $1 AND balance >= $2
	`, request.UserID, request.Amount)
	if err != nil {
		return fmt.Errorf("debit account: %w", err)
	}
	success := debit.RowsAffected() == 1
	if success {
		_, err := tx.Exec(ctx, `
			UPDATE payments SET success = true
			WHERE order_id = $1
		`, request.OrderID)
		if err != nil {
			return fmt.Errorf("record successful payment: %w", err)
		}
	}
	payload, err := json.Marshal(paymentResult{OrderID: request.OrderID, Success: success})
	if err != nil {
		return fmt.Errorf("encode payment result: %w", err)
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO outbox (id, order_id, payload)
		VALUES ($1, $2, $3::jsonb)
	`, rand.Text(), request.OrderID, string(payload))
	if err != nil {
		return fmt.Errorf("save payment result to outbox: %w", err)
	}
	return nil
}

func RunPaymentProcessor(ctx context.Context, db *pgxpool.Pool) {
	for ctx.Err() == nil {
		attempt, cancel := context.WithTimeout(ctx, 5*time.Second)
		processed, err := ProcessNext(attempt, db)
		cancel()
		if err != nil && ctx.Err() == nil {
			log.Printf("process payment: %v", err)
		}
		if err == nil && processed {
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}
