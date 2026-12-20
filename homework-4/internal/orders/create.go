package orders

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrInvalidOrder = errors.New("user ID, positive amount and description are required")

type Order struct {
	ID          string `json:"id"`
	UserID      string `json:"user_id" db:"user_id"`
	Amount      int64  `json:"amount"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

type paymentRequested struct {
	OrderID string `json:"order_id"`
	UserID  string `json:"user_id"`
	Amount  int64  `json:"amount"`
}

func CreateOrder(ctx context.Context, db *pgxpool.Pool, userID string, amount int64, description string) (Order, error) {
	userID = strings.TrimSpace(userID)
	description = strings.TrimSpace(description)
	if userID == "" || amount <= 0 || description == "" {
		return Order{}, ErrInvalidOrder
	}
	order := Order{ID: rand.Text(), UserID: userID, Amount: amount, Description: description}
	messageID := rand.Text()
	payload, err := json.Marshal(paymentRequested{OrderID: order.ID, UserID: order.UserID, Amount: order.Amount})
	if err != nil {
		return Order{}, fmt.Errorf("encode payment request: %w", err)
	}
	err = pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			INSERT INTO orders (id, user_id, amount, description)
			VALUES ($1, $2, $3, $4)
			RETURNING status
		`, order.ID, order.UserID, order.Amount, order.Description).Scan(&order.Status)
		if err != nil {
			return fmt.Errorf("insert order: %w", err)
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO outbox (id, order_id, payload)
			VALUES ($1, $2, $3::jsonb)
		`, messageID, order.ID, string(payload))
		if err != nil {
			return fmt.Errorf("insert payment request into outbox: %w", err)
		}
		return nil
	})
	if err != nil {
		return Order{}, fmt.Errorf("create order: %w", err)
	}
	return order, nil
}
