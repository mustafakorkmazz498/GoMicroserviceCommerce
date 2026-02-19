package domain

import "time"

type OutboxEvent struct {
	ID         string
	RoutingKey string
	Payload    []byte
	PublishedAt *time.Time
	CreatedAt  time.Time
}

type StockItem struct {
	SKU          string
	AvailableQty int
	ReservedQty  int
}

