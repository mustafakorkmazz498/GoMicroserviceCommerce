package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rabbitmq/amqp091-go"

	"github.com/example/go-commerce/services/order-service/internal/config"
)

type HealthHandler struct {
	cfg  config.Config
	db   *pgxpool.Pool
	conn *amqp091.Connection
	ch   *amqp091.Channel
}

func NewHealthHandler(cfg config.Config, db *pgxpool.Pool, conn *amqp091.Connection, ch *amqp091.Channel) *HealthHandler {
	return &HealthHandler{cfg: cfg, db: db, conn: conn, ch: ch}
}

func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 1*time.Second)
	defer cancel()

	dbOK := h.db.Ping(ctx) == nil
	rabbitOK := h.conn != nil && !h.conn.IsClosed() && h.ch != nil && !h.ch.IsClosed()

	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"service": h.cfg.ServiceName,
		"dependencies": map[string]any{
			"postgres": dbOK,
			"rabbitmq": rabbitOK,
		},
		"consumer_ready": true,
	})
}

