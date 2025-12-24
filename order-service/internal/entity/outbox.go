package entity

import "time"

type OutboxEvent struct {
	ID        int       `json:"id"`
	Payload   []byte    `json:"payload"`
	Topic     string    `json:"topic"`
	CreatedAt time.Time `json:"created_at"`
	Status    string    `json:"status"` // PENDING, PROCESSED
}
