package repository

import (
	"context"

	"github.com/Xausdorf/online-store/order-service/internal/entity"
)

type OrderRepository interface {
	// CreateOrderWithOutbox creates order and uses the generated ID to create the outbox event in the same transaction.
	CreateOrderWithOutbox(ctx context.Context, order *entity.Order, createEvent func(orderID int) *entity.OutboxEvent) error
	GetOrder(ctx context.Context, id int) (*entity.Order, error)
	GetOrdersByUserID(ctx context.Context, userID int) ([]*entity.Order, error)
	UpdateOrderStatus(ctx context.Context, id int, status entity.OrderStatus) error
	GetPendingOutboxEvents(ctx context.Context, limit int) ([]*entity.OutboxEvent, error)
	DeleteOutboxEvents(ctx context.Context, ids []int) error
}
