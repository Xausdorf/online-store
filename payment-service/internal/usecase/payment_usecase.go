package usecase

import (
	"context"
	"encoding/json"

	"github.com/Xausdorf/online-store/payment-service/internal/entity"
	"github.com/Xausdorf/online-store/payment-service/internal/repository"
)

type PaymentUseCase struct {
	repo repository.PaymentRepository
}

func NewPaymentUseCase(repo repository.PaymentRepository) *PaymentUseCase {
	return &PaymentUseCase{repo: repo}
}

func (uc *PaymentUseCase) ProcessPayment(ctx context.Context, orderID int64, userID int, amount int64) error {
	createEvent := func(status string) *entity.OutboxEvent {
		payloadStruct := struct {
			OrderID int64  `json:"order_id"`
			Status  string `json:"status"`
		}{
			OrderID: orderID,
			Status:  status,
		}
		payload, _ := json.Marshal(payloadStruct)

		return &entity.OutboxEvent{
			Topic:   "payments.processed",
			Payload: payload,
		}
	}

	return uc.repo.ProcessPayment(ctx, userID, amount, createEvent)
}

func (uc *PaymentUseCase) CreateAccount(ctx context.Context, userID int) error {
	return uc.repo.CreateAccount(ctx, userID)
}

func (uc *PaymentUseCase) GetBalance(ctx context.Context, userID int) (*entity.Account, error) {
	return uc.repo.GetBalance(ctx, userID)
}

func (uc *PaymentUseCase) Deposit(ctx context.Context, userID int, amount int64) error {
	return uc.repo.Deposit(ctx, userID, amount)
}
