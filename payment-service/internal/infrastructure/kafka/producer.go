package kafka

import (
	"context"
	"log"
	"time"

	"github.com/Xausdorf/online-store/payment-service/internal/repository"
	"github.com/segmentio/kafka-go"
)

type OutboxProcessor struct {
	repo   repository.PaymentRepository
	writer *kafka.Writer
}

func NewOutboxProcessor(repo repository.PaymentRepository, brokers []string) *OutboxProcessor {
	w := &kafka.Writer{
		Addr:     kafka.TCP(brokers...),
		Balancer: &kafka.LeastBytes{},
	}
	return &OutboxProcessor{
		repo:   repo,
		writer: w,
	}
}

func (p *OutboxProcessor) Start(ctx context.Context) {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			p.writer.Close()
			return
		case <-ticker.C:
			p.processBatch(ctx)
		}
	}
}

func (p *OutboxProcessor) processBatch(ctx context.Context) {
	events, err := p.repo.GetPendingOutboxEvents(ctx, 10)
	if err != nil {
		log.Printf("Failed to get pending events: %v", err)
		return
	}

	if len(events) == 0 {
		return
	}

	for _, event := range events {
		msg := kafka.Message{
			Topic: event.Topic,
			Value: event.Payload,
		}

		if err := p.writer.WriteMessages(ctx, msg); err != nil {
			log.Printf("Failed to write message to kafka: %v", err)
			continue
		}

		if err := p.repo.DeleteOutboxEvents(ctx, []int{event.ID}); err != nil {
			log.Printf("Failed to delete outbox event: %v", err)
		}
	}
}
