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

	"github.com/example/go-commerce/services/order-service/internal/domain"
	"github.com/example/go-commerce/services/order-service/internal/events"
)

var ErrIdempotencyKeyConflict = errors.New("idempotency key exists with different order")
var ErrOrderNotFound = errors.New("order not found")

type Postgres struct {
	db *pgxpool.Pool
}

func NewPostgres(db *pgxpool.Pool) *Postgres {
	return &Postgres{db: db}
}

func (p *Postgres) CreateOrderWithOutbox(
	ctx context.Context,
	idempotencyKey string,
	customerID string,
	items []domain.OrderItem,
	address string,
	correlationID string,
) (domain.Order, bool, error) {
	tx, err := p.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return domain.Order{}, false, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	existingOrderID, has, err := p.findIdempotencyKey(ctx, tx, idempotencyKey)
	if err != nil {
		return domain.Order{}, false, err
	}
	if has {
		ord, err := p.getOrderForUpdate(ctx, tx, existingOrderID)
		if err != nil {
			return domain.Order{}, false, err
		}
		items, err := p.getOrderItems(ctx, tx, ord.ID)
		if err != nil {
			return domain.Order{}, false, err
		}
		ord.Items = items
		if err := tx.Commit(ctx); err != nil {
			return domain.Order{}, false, err
		}
		return ord, false, nil
	}

	orderID := uuid.NewString()
	createdAt := time.Now().UTC()
	ord := domain.Order{
		ID:         orderID,
		CustomerID: customerID,
		Status:     "CREATED",
		CreatedAt:  createdAt,
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO orders(id, customer_id, status, created_at)
		VALUES ($1, $2, $3, $4)
	`, ord.ID, ord.CustomerID, ord.Status, ord.CreatedAt)
	if err != nil {
		return domain.Order{}, false, err
	}

	for _, item := range items {
		_, err = tx.Exec(ctx, `
			INSERT INTO order_items(order_id, sku, qty)
			VALUES ($1, $2, $3)
		`, ord.ID, item.SKU, item.Qty)
		if err != nil {
			return domain.Order{}, false, err
		}
		ord.Items = append(ord.Items, domain.OrderItem{SKU: item.SKU, Qty: item.Qty})
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO idempotency_keys(key, order_id, created_at)
		VALUES ($1, $2, NOW())
	`, idempotencyKey, ord.ID)
	if err != nil {
		return domain.Order{}, false, err
	}

	env := events.Envelope{
		EventID:       uuid.NewString(),
		EventType:     events.EventTypeOrderCreated,
		EventVersion:  events.EventVersionV1,
		OccurredAt:    time.Now().UTC(),
		Producer:      "order-service",
		CausationID:   correlationID,
		CorrelationID: correlationID,
		Payload: events.OrderCreatedPayload{
			OrderID:    ord.ID,
			CustomerID: ord.CustomerID,
			Address:    address,
			Items:      toOrderCreatedItems(items),
			Status:     ord.Status,
		},
	}
	payload, err := json.Marshal(env)
	if err != nil {
		return domain.Order{}, false, err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO outbox(id, event_type, payload_json, occurred_at, sent_at, retry_count)
		VALUES ($1, $2, $3::jsonb, NOW(), NULL, 0)
	`, uuid.NewString(), contracts.EventTypeOrderCreatedV1, payload)
	if err != nil {
		return domain.Order{}, false, err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Order{}, false, err
	}

	return ord, true, nil
}

func (p *Postgres) GetOrderByID(ctx context.Context, orderID string) (domain.Order, error) {
	row := p.db.QueryRow(ctx, `
		SELECT id, customer_id, status, created_at
		FROM orders
		WHERE id = $1
	`, orderID)

	var ord domain.Order
	if err := row.Scan(&ord.ID, &ord.CustomerID, &ord.Status, &ord.CreatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Order{}, ErrOrderNotFound
		}
		return domain.Order{}, err
	}

	rows, err := p.db.Query(ctx, `SELECT sku, qty FROM order_items WHERE order_id = $1 ORDER BY sku ASC`, orderID)
	if err != nil {
		return domain.Order{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var it domain.OrderItem
		if err := rows.Scan(&it.SKU, &it.Qty); err != nil {
			return domain.Order{}, err
		}
		ord.Items = append(ord.Items, it)
	}
	if rows.Err() != nil {
		return domain.Order{}, rows.Err()
	}

	return ord, nil
}

func (p *Postgres) findIdempotencyKey(ctx context.Context, tx pgx.Tx, key string) (string, bool, error) {
	var orderID string
	err := tx.QueryRow(ctx, `SELECT order_id FROM idempotency_keys WHERE key = $1`, key).Scan(&orderID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", false, nil
		}
		return "", false, err
	}
	return orderID, true, nil
}

func (p *Postgres) getOrderForUpdate(ctx context.Context, tx pgx.Tx, orderID string) (domain.Order, error) {
	var ord domain.Order
	err := tx.QueryRow(ctx, `
		SELECT id, customer_id, status, created_at
		FROM orders
		WHERE id = $1
	`, orderID).Scan(&ord.ID, &ord.CustomerID, &ord.Status, &ord.CreatedAt)
	if err != nil {
		return domain.Order{}, err
	}
	return ord, nil
}

func (p *Postgres) getOrderItems(ctx context.Context, tx pgx.Tx, orderID string) ([]domain.OrderItem, error) {
	rows, err := tx.Query(ctx, `SELECT sku, qty FROM order_items WHERE order_id = $1 ORDER BY sku ASC`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.OrderItem, 0)
	for rows.Next() {
		var it domain.OrderItem
		if err := rows.Scan(&it.SKU, &it.Qty); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	if rows.Err() != nil {
		return nil, rows.Err()
	}
	return items, nil
}

func (p *Postgres) FetchUnpublishedOutbox(ctx context.Context, limit int) ([]domain.OutboxEvent, error) {
	rows, err := p.db.Query(ctx, `
		SELECT id, event_type, payload_json, occurred_at, sent_at, retry_count
		FROM outbox
		WHERE sent_at IS NULL
		ORDER BY occurred_at ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]domain.OutboxEvent, 0, limit)
	for rows.Next() {
		var e domain.OutboxEvent
		if err := rows.Scan(&e.ID, &e.EventType, &e.Payload, &e.OccurredAt, &e.SentAt, &e.RetryCount); err != nil {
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
	_, err := p.db.Exec(ctx, `UPDATE outbox SET sent_at = NOW() WHERE id = $1`, eventID)
	return err
}

func (p *Postgres) IncrementOutboxRetry(ctx context.Context, eventID string) error {
	_, err := p.db.Exec(ctx, `UPDATE outbox SET retry_count = retry_count + 1 WHERE id = $1`, eventID)
	return err
}

func toOrderCreatedItems(items []domain.OrderItem) []contracts.OrderCreatedItem {
	result := make([]contracts.OrderCreatedItem, 0, len(items))
	for _, it := range items {
		result = append(result, contracts.OrderCreatedItem{SKU: it.SKU, Qty: it.Qty})
	}
	return result
}

