package domain

import "time"

type Order struct {
	ID         string
	CustomerID string
	Status     string
	CreatedAt  time.Time
	Items      []OrderItem
}

type OrderItem struct {
	SKU string
	Qty int
}

type OutboxEvent struct {
	ID         string
	EventType  string
	Payload    []byte
	OccurredAt time.Time
	SentAt     *time.Time
	RetryCount int
}

