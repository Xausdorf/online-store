package entity

import "time"

type Account struct {
	UserID    int       `json:"user_id"`
	Balance   int64     `json:"balance"` // cents
	UpdatedAt time.Time `json:"updated_at"`
}

type OutboxEvent struct {
	ID        int       `json:"id"`
	Payload   []byte    `json:"payload"`
	Topic     string    `json:"topic"`
	CreatedAt time.Time `json:"created_at"`
	Status    string    `json:"status"`
}
