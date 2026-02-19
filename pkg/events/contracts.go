package events

import "time"

type Envelope struct {
	EventID       string    `json:"event_id"`
	EventType     string    `json:"event_type"`
	EventVersion  string    `json:"event_version"`
	OccurredAt    time.Time `json:"occurred_at"`
	Source        string    `json:"source"`
	CorrelationID string    `json:"correlation_id"`
	Payload       any       `json:"payload"`
}

