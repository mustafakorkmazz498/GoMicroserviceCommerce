package domain

import "time"

type OutboxEvent struct {
	ID          string
	RoutingKey  string
	Payload     []byte
	PublishedAt *time.Time
	CreatedAt   time.Time
}

