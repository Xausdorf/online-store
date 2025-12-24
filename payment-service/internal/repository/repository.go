package repository

import (
	"context"

	"github.com/Xausdorf/online-store/payment-service/internal/entity"
)

type PaymentRepository interface {
	CreateAccount(ctx context.Context, userID int) error
	GetBalance(ctx context.Context, userID int) (*entity.Account, error)
	Deposit(ctx context.Context, userID int, amount int64) error
	// ProcessPayment atomically tries to deduct balance and creates an outbox event with the result.
	ProcessPayment(ctx context.Context, userID int, amount int64, createEvent func(status string) *entity.OutboxEvent) error

	GetPendingOutboxEvents(ctx context.Context, limit int) ([]*entity.OutboxEvent, error)
	DeleteOutboxEvents(ctx context.Context, ids []int) error
}
