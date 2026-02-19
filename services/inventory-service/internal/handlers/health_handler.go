package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"

	"github.com/example/go-commerce/services/inventory-service/internal/config"
	"github.com/example/go-commerce/services/inventory-service/internal/subscriber"
)

type HealthHandler struct {
	cfg      config.Config
	db       *pgxpool.Pool
	rdb      *redis.Client
	conn     *amqp091.Connection
	ch       *amqp091.Channel
	consumer *subscriber.OrderCreatedConsumer
}

func NewHealthHandler(cfg config.Config, db *pgxpool.Pool, rdb *redis.Client, conn *amqp091.Connection, ch *amqp091.Channel, consumer *subscriber.OrderCreatedConsumer) *HealthHandler {
	return &HealthHandler{cfg: cfg, db: db, rdb: rdb, conn: conn, ch: ch, consumer: consumer}
}

func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 1*time.Second)
	defer cancel()

	dbOK := h.db.Ping(ctx) == nil
	redisOK := h.rdb.Ping(ctx).Err() == nil
	rabbitOK := h.conn != nil && !h.conn.IsClosed() && h.ch != nil && !h.ch.IsClosed()

	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"service": h.cfg.ServiceName,
		"dependencies": map[string]any{
			"postgres": dbOK,
			"redis":    redisOK,
			"rabbitmq": rabbitOK,
		},
		"consumer_ready": h.consumer.IsReady(),
	})
}

