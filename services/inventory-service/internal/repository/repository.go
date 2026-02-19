package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	contracts "github.com/example/go-commerce/pkg/contracts/events"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/example/go-commerce/services/inventory-service/internal/domain"
	"github.com/example/go-commerce/services/inventory-service/internal/events"
)

type Postgres struct {
	db  *pgxpool.Pool
	rdb *redis.Client
}

var (
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrInvalidPayload    = errors.New("invalid order payload")
	ErrNotFound          = errors.New("not found")
)

func NewPostgres(db *pgxpool.Pool, rdb *redis.Client) *Postgres {
	return &Postgres{db: db, rdb: rdb}
}

func (p *Postgres) AcquireReservationLock(ctx context.Context, orderID string) (bool, error) {
	reservationKey := "lock:reservation:" + orderID
	return p.rdb.SetNX(ctx, reservationKey, "1", 30*time.Minute).Result()
}

func (p *Postgres) ReserveAndQueueStockReserved(ctx context.Context, env events.Envelope, payload events.OrderCreatedPayload) error {
	if strings.TrimSpace(payload.OrderID) == "" || strings.TrimSpace(env.EventID) == "" {
		return ErrInvalidPayload
	}
	if len(payload.Items) == 0 {
		return ErrInvalidPayload
	}

	tx, err := p.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var processedExists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM processed_events WHERE event_id = $1)`, env.EventID).Scan(&processedExists); err != nil {
		return err
	}
	if processedExists {
		return nil
	}

	reservationMap := buildReservationMap(payload.Items)
	for sku, qty := range reservationMap {
		if strings.TrimSpace(sku) == "" || qty <= 0 {
			return ErrInvalidPayload
		}

		cmd, execErr := tx.Exec(ctx, `
			UPDATE products_stock
			SET available_qty = available_qty - $1,
				reserved_qty = reserved_qty + $1,
				updated_at = NOW()
			WHERE sku = $2 AND available_qty >= $1
		`, qty, sku)
		if execErr != nil {
			return execErr
		}
		if cmd.RowsAffected() == 0 {
			return fmt.Errorf("%w: sku=%s", ErrInsufficientStock, sku)
		}

		_, execErr = tx.Exec(ctx, `
			INSERT INTO inventory_reservations(id, order_id, event_id, sku, quantity, status, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, NOW())
		`, uuid.NewString(), payload.OrderID, env.EventID, sku, qty, "RESERVED")
		if execErr != nil {
			return execErr
		}
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO processed_events(event_id, order_id, processed_at)
		VALUES ($1, $2, NOW())
	`, env.EventID, payload.OrderID)
	if err != nil {
		return err
	}

	firstSKU, firstQty := firstReservation(reservationMap)

	reserved := events.Envelope{
		EventID:       uuid.NewString(),
		EventType:     events.EventTypeStockReserved,
		EventVersion:  events.EventVersionV1,
		OccurredAt:    time.Now().UTC(),
		Producer:      "inventory-service",
		CausationID:   env.EventID,
		Source:        "inventory-service",
		CorrelationID: env.CorrelationID,
		Payload: events.StockReservedPayload{
			OrderID: payload.OrderID,
			SKU:     firstSKU,
			Qty:     firstQty,
			Items:   reservationItems(reservationMap),
			Status:  "RESERVED",
		},
	}
	raw, err := json.Marshal(reserved)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO outbox_events(id, aggregate_type, aggregate_id, event_type, routing_key, payload, created_at)
		VALUES ($1, $2, $3, $4, $5, $6::jsonb, NOW())
	`, uuid.NewString(), "inventory", payload.OrderID, contracts.EventTypeStockReservedV1, contracts.RoutingKeyStockReserved, raw)
	if err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return err
	}

	reservationRaw, err := json.Marshal(reservationMap)
	if err != nil {
		return err
	}
	if err := p.rdb.Set(ctx, reservationRedisKey(payload.OrderID), reservationRaw, reservationTTL()).Err(); err != nil {
		return err
	}

	if err := p.rdb.Set(ctx, processedEventRedisKey(env.EventID), "1", reservationTTL()).Err(); err != nil {
		return err
	}

	return nil
}

func (p *Postgres) GetStockBySKU(ctx context.Context, sku string) (domain.StockItem, error) {
	var item domain.StockItem
	err := p.db.QueryRow(ctx, `SELECT sku, available_qty, reserved_qty FROM products_stock WHERE sku = $1`, sku).
		Scan(&item.SKU, &item.AvailableQty, &item.ReservedQty)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.StockItem{}, ErrNotFound
		}
		return domain.StockItem{}, err
	}
	return item, nil
}

func (p *Postgres) SeedStock(ctx context.Context, sku string, qty int) error {
	if strings.TrimSpace(sku) == "" || qty <= 0 {
		return ErrInvalidPayload
	}
	_, err := p.db.Exec(ctx, `
		INSERT INTO products_stock(sku, available_qty, reserved_qty, updated_at)
		VALUES ($1, $2, 0, NOW())
		ON CONFLICT (sku)
		DO UPDATE SET available_qty = EXCLUDED.available_qty, updated_at = NOW()
	`, sku, qty)
	return err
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

func reservationRedisKey(orderID string) string {
	return "reservation:" + orderID
}

func processedEventRedisKey(eventID string) string {
	return "processed:event:" + eventID
}

func reservationTTL() time.Duration {
	return 15 * time.Minute
}

func buildReservationMap(items []events.OrderCreatedItem) map[string]int {
	res := make(map[string]int, len(items))
	for _, it := range items {
		res[it.SKU] += it.Qty
	}
	return res
}

func reservationItems(m map[string]int) []events.OrderCreatedItem {
	items := make([]events.OrderCreatedItem, 0, len(m))
	for sku, qty := range m {
		items = append(items, events.OrderCreatedItem{SKU: sku, Qty: qty})
	}
	return items
}

func firstReservation(m map[string]int) (string, int) {
	for sku, qty := range m {
		return sku, qty
	}
	return "", 0
}

