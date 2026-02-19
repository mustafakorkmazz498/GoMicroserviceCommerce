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

	"github.com/example/go-commerce/services/payment-mock/internal/domain"
	"github.com/example/go-commerce/services/payment-mock/internal/events"
)

type Postgres struct {
	db *pgxpool.Pool
}

var ErrPaymentNotFound = errors.New("payment not found")

func NewPostgres(db *pgxpool.Pool) *Postgres {
	return &Postgres{db: db}
}

func (p *Postgres) ApprovePaymentFromStockReserved(ctx context.Context, env events.Envelope, payload events.StockReservedPayload) error {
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

	_, err = tx.Exec(ctx, `
		INSERT INTO payments(id, order_id, status, created_at)
		VALUES ($1, $2, $3, NOW())
	`, uuid.NewString(), payload.OrderID, "APPROVED")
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

	approved := events.Envelope{
		EventID:       uuid.NewString(),
		EventType:     events.EventTypePaymentApproved,
		EventVersion:  events.EventVersionV1,
		OccurredAt:    time.Now().UTC(),
		Producer:      "payment-mock",
		CausationID:   env.EventID,
		Source:        "payment-mock",
		CorrelationID: env.CorrelationID,
		Payload: events.PaymentApprovedPayload{
			OrderID: payload.OrderID,
			Status:  "APPROVED",
			Amount:  100,
		},
	}
	raw, err := json.Marshal(approved)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO outbox_events(id, aggregate_type, aggregate_id, event_type, routing_key, payload, created_at)
		VALUES ($1, $2, $3, $4, $5, $6::jsonb, NOW())
	`, uuid.NewString(), "payment", payload.OrderID, contracts.EventTypePaymentApprovedV1, contracts.RoutingKeyPaymentApproved, raw)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (p *Postgres) GetPaymentByOrderID(ctx context.Context, orderID string) (string, time.Time, error) {
	var status string
	var createdAt time.Time
	err := p.db.QueryRow(ctx, `SELECT status, created_at FROM payments WHERE order_id = $1`, orderID).Scan(&status, &createdAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", time.Time{}, ErrPaymentNotFound
		}
		return "", time.Time{}, err
	}
	return status, createdAt, nil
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

