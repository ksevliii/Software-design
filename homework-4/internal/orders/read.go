package orders

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func ListOrders(ctx context.Context, db *pgxpool.Pool, userID string) ([]Order, error) {
	rows, err := db.Query(ctx, `
		SELECT id, user_id, amount, description, status
		FROM orders
		WHERE user_id = $1
		ORDER BY id
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("query orders: %w", err)
	}
	orders, err := pgx.CollectRows(rows, pgx.RowToStructByName[Order])
	if err != nil {
		return nil, fmt.Errorf("read orders: %w", err)
	}
	return orders, nil
}

func GetOrder(ctx context.Context, db *pgxpool.Pool, userID, orderID string) (Order, error) {
	var order Order
	err := db.QueryRow(ctx, `
		SELECT id, user_id, amount, description, status
		FROM orders
		WHERE id = $1 AND user_id = $2
	`, orderID, userID).Scan(&order.ID, &order.UserID, &order.Amount, &order.Description, &order.Status)
	if err != nil {
		return Order{}, fmt.Errorf("read order: %w", err)
	}
	return order, nil
}
