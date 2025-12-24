package kafka

import (
	"context"
	"encoding/json"
	"log"

	"github.com/Xausdorf/online-store/payment-service/internal/usecase"
	"github.com/segmentio/kafka-go"
)

type Consumer struct {
	uc     *usecase.PaymentUseCase
	reader *kafka.Reader
}

func NewConsumer(uc *usecase.PaymentUseCase, brokers []string, topic string, groupID string) *Consumer {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: brokers,
		Topic:   topic,
		GroupID: groupID,
	})
	return &Consumer{
		uc:     uc,
		reader: r,
	}
}

func (c *Consumer) Start(ctx context.Context) {
	defer c.reader.Close()

	for {
		m, err := c.reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("Error reading message: %v", err)
			continue
		}
		c.processMessage(ctx, m)
	}
}

func (c *Consumer) processMessage(ctx context.Context, m kafka.Message) {
	var event struct {
		OrderID int64 `json:"order_id"`
		UserID  int   `json:"user_id"`
		Amount  int64 `json:"amount"`
	}

	if err := json.Unmarshal(m.Value, &event); err != nil {
		log.Printf("Failed to unmarshal order event: %v", err)
		return
	}

	log.Printf("Processing payment for Order %d", event.OrderID)
	if err := c.uc.ProcessPayment(ctx, event.OrderID, event.UserID, event.Amount); err != nil {
		log.Printf("Failed to process payment: %v", err)
	}
}
