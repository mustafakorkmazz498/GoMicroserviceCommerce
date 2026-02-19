package repository

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	contracts "github.com/example/go-commerce/pkg/contracts/events"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/example/go-commerce/services/shipping-service/internal/domain"
	"github.com/example/go-commerce/services/shipping-service/internal/events"
)

type Postgres struct {
	db *pgxpool.Pool
}

var ErrShipmentNotFound = errors.New("shipment not found")

func NewPostgres(db *pgxpool.Pool) *Postgres {
	return &Postgres{db: db}
}

func (p *Postgres) CreateShipmentFromPaymentApproved(ctx context.Context, env events.Envelope, payload events.PaymentApprovedPayload) error {
	tx, err := p.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var processed bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM processed_events WHERE event_id = $1)`, env.EventID).Scan(&processed); err != nil {
		return err
	}
	if processed {
		return nil
	}

	shipmentID := uuid.NewString()
	_, err = tx.Exec(ctx, `
		INSERT INTO shipments(id, order_id, status, created_at)
		VALUES ($1, $2, $3, NOW())
	`, shipmentID, payload.OrderID, "CREATED")
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO processed_events(event_id, order_id, processed_at)
		VALUES ($1, $2, NOW())
	`, env.EventID, payload.OrderID)
	if err != nil {
		return err
	}

	created := events.Envelope{
		EventID:       uuid.NewString(),
		EventType:     events.EventTypeShipmentCreated,
		EventVersion:  events.EventVersionV1,
		OccurredAt:    time.Now().UTC(),
		Producer:      "shipping-service",
		CausationID:   env.EventID,
		Source:        "shipping-service",
		CorrelationID: env.CorrelationID,
		Payload: events.ShipmentCreatedPayload{
			OrderID:    payload.OrderID,
			ShipmentID: shipmentID,
			Status:     "CREATED",
		},
	}
	raw, err := json.Marshal(created)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO outbox_events(id, aggregate_type, aggregate_id, event_type, routing_key, payload, created_at)
		VALUES ($1, $2, $3, $4, $5, $6::jsonb, NOW())
	`, uuid.NewString(), "shipping", payload.OrderID, contracts.EventTypeShipmentCreatedV1, contracts.RoutingKeyShipmentCreated, raw)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (p *Postgres) GetShipmentByOrderID(ctx context.Context, orderID string) (string, string, time.Time, error) {
	var shipmentID string
	var status string
	var createdAt time.Time
	err := p.db.QueryRow(ctx, `SELECT id, status, created_at FROM shipments WHERE order_id = $1`, orderID).Scan(&shipmentID, &status, &createdAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", "", time.Time{}, ErrShipmentNotFound
		}
		return "", "", time.Time{}, err
	}
	return shipmentID, status, createdAt, nil
}

func (p *Postgres) FetchUnpublishedOutbox(ctx context.Context, limit int) ([]domain.OutboxEvent, error) {
	rows, err := p.db.Query(ctx, `
		SELECT id, routing_key, payload, published_at, created_at
		FROM outbox_events
		WHERE published_at IS NULL
		ORDER BY created_at ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]domain.OutboxEvent, 0, limit)
	for rows.Next() {
		var e domain.OutboxEvent
		if err := rows.Scan(&e.ID, &e.RoutingKey, &e.Payload, &e.PublishedAt, &e.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	if rows.Err() != nil {
		return nil, rows.Err()
	}
	return result, nil
}

func (p *Postgres) MarkOutboxPublished(ctx context.Context, eventID string) error {
	_, err := p.db.Exec(ctx, `UPDATE outbox_events SET published_at = NOW() WHERE id = $1`, eventID)
	return err
}

