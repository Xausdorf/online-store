package entity

import "time"

type OrderStatus string

const (
	OrderStatusNew       OrderStatus = "NEW"
	OrderStatusFinished  OrderStatus = "FINISHED"
	OrderStatusCancelled OrderStatus = "CANCELLED"
)

type Order struct {
	ID        int         `json:"id"`
	UserID    int         `json:"user_id"`
	Item      string      `json:"item"`
	Amount    int64       `json:"amount"` // in cents
	Status    OrderStatus `json:"status"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
}
