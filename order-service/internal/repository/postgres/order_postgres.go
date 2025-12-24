package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Xausdorf/online-store/order-service/internal/entity"
	"github.com/Xausdorf/online-store/order-service/internal/repository"
	"github.com/lib/pq"
)

type OrderRepo struct {
	db *sql.DB
}

func NewOrderRepo(db *sql.DB) repository.OrderRepository {
	return &OrderRepo{db: db}
}

func (r *OrderRepo) CreateOrderWithOutbox(ctx context.Context, order *entity.Order, createEvent func(orderID int) *entity.OutboxEvent) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	err = tx.QueryRowContext(ctx, `
		INSERT INTO orders (user_id, item, amount, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`, order.UserID, order.Item, order.Amount, order.Status).Scan(&order.ID, &order.CreatedAt, &order.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to insert order: %w", err)
	}

	event := createEvent(order.ID)
	err = tx.QueryRowContext(ctx, `
		INSERT INTO outbox (payload, topic, status, created_at)
		VALUES ($1, $2, 'PENDING', NOW())
		RETURNING id, created_at
	`, event.Payload, event.Topic).Scan(&event.ID, &event.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to insert outbox event: %w", err)
	}

	return tx.Commit()
}

func (r *OrderRepo) GetOrder(ctx context.Context, id int) (*entity.Order, error) {
	order := &entity.Order{}
	err := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, item, amount, status, created_at, updated_at
		FROM orders WHERE id = $1
	`, id).Scan(&order.ID, &order.UserID, &order.Item, &order.Amount, &order.Status, &order.CreatedAt, &order.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return order, nil
}

func (r *OrderRepo) GetOrdersByUserID(ctx context.Context, userID int) ([]*entity.Order, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, item, amount, status, created_at, updated_at
		FROM orders WHERE user_id = $1 ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*entity.Order
	for rows.Next() {
		o := &entity.Order{}
		if err := rows.Scan(&o.ID, &o.UserID, &o.Item, &o.Amount, &o.Status, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, nil
}

func (r *OrderRepo) UpdateOrderStatus(ctx context.Context, id int, status entity.OrderStatus) error {
	_, err := r.db.ExecContext(ctx, `UPDATE orders SET status = $1, updated_at = NOW() WHERE id = $2`, status, id)
	return err
}

func (r *OrderRepo) GetPendingOutboxEvents(ctx context.Context, limit int) ([]*entity.OutboxEvent, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, payload, topic, status, created_at
		FROM outbox
		WHERE status = 'PENDING'
		ORDER BY created_at ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*entity.OutboxEvent
	for rows.Next() {
		e := &entity.OutboxEvent{}
		if err := rows.Scan(&e.ID, &e.Payload, &e.Topic, &e.Status, &e.CreatedAt); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, nil
}

func (r *OrderRepo) DeleteOutboxEvents(ctx context.Context, ids []int) error {
	if len(ids) == 0 {
		return nil
	}
	query := `DELETE FROM outbox WHERE id = ANY($1)`
	_, err := r.db.ExecContext(ctx, query, pq.Array(ids))
	return err
}
