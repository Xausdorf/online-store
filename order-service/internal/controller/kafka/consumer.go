package kafka

import (
	"context"
	"encoding/json"
	"log"

	"github.com/Xausdorf/online-store/order-service/internal/entity"
	"github.com/Xausdorf/online-store/order-service/internal/repository"
	"github.com/segmentio/kafka-go"
)

type Consumer struct {
	repo   repository.OrderRepository
	reader *kafka.Reader
}

func NewConsumer(repo repository.OrderRepository, brokers []string, topic string, groupID string) *Consumer {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: brokers,
		Topic:   topic,
		GroupID: groupID,
	})
	return &Consumer{
		repo:   repo,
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
		OrderID int64  `json:"order_id"`
		Status  string `json:"status"` // "SUCCESS", "FAIL"
	}

	if err := json.Unmarshal(m.Value, &event); err != nil {
		log.Printf("Failed to unmarshal payment event: %v", err)
		return
	}

	var newStatus entity.OrderStatus
	switch event.Status {
	case "SUCCESS":
		newStatus = entity.OrderStatusFinished
	case "FAIL":
		newStatus = entity.OrderStatusCancelled
	default:
		log.Printf("Unknown payment status: %s", event.Status)
		return
	}

	if err := c.repo.UpdateOrderStatus(ctx, int(event.OrderID), newStatus); err != nil {
		log.Printf("Failed to update order status: %v", err)
	} else {
		log.Printf("Order %d status updated to %s", event.OrderID, newStatus)
	}
}
