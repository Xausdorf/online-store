package usecase

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Xausdorf/online-store/order-service/internal/entity"
	"github.com/Xausdorf/online-store/order-service/internal/repository"
)

type OrderUseCase struct {
	repo repository.OrderRepository
}

func NewOrderUseCase(repo repository.OrderRepository) *OrderUseCase {
	return &OrderUseCase{repo: repo}
}

func (uc *OrderUseCase) CreateOrder(ctx context.Context, userID int, item string, amount int64) (*entity.Order, error) {
	order := &entity.Order{
		UserID: userID,
		Item:   item,
		Amount: amount,
		Status: entity.OrderStatusNew,
	}

	createEvent := func(orderID int) *entity.OutboxEvent {
		payloadStruct := struct {
			OrderID int64 `json:"order_id"`
			UserID  int   `json:"user_id"`
			Amount  int64 `json:"amount"`
		}{
			OrderID: int64(orderID),
			UserID:  userID,
			Amount:  amount,
		}

		payload, _ := json.Marshal(payloadStruct)

		return &entity.OutboxEvent{
			Topic:   "orders.created",
			Payload: payload,
		}
	}

	if err := uc.repo.CreateOrderWithOutbox(ctx, order, createEvent); err != nil {
		return nil, fmt.Errorf("UseCase.CreateOrder: %w", err)
	}

	return order, nil
}

func (uc *OrderUseCase) GetOrders(ctx context.Context, userID int) ([]*entity.Order, error) {
	return uc.repo.GetOrdersByUserID(ctx, userID)
}
