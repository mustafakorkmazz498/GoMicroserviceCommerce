package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rabbitmq/amqp091-go"

	"github.com/example/go-commerce/services/shipping-service/internal/config"
	"github.com/example/go-commerce/services/shipping-service/internal/subscriber"
)

type HealthHandler struct {
	cfg      config.Config
	db       *pgxpool.Pool
	conn     *amqp091.Connection
	ch       *amqp091.Channel
	consumer *subscriber.PaymentApprovedConsumer
}

func NewHealthHandler(cfg config.Config, db *pgxpool.Pool, conn *amqp091.Connection, ch *amqp091.Channel, consumer *subscriber.PaymentApprovedConsumer) *HealthHandler {
	return &HealthHandler{cfg: cfg, db: db, conn: conn, ch: ch, consumer: consumer}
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
		"consumer_ready": h.consumer.IsReady(),
	})
}

