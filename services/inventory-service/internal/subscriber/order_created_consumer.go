package subscriber

import (
	"context"
	"encoding/json"
	"sync/atomic"
	"time"

	contracts "github.com/example/go-commerce/pkg/contracts/events"
	"github.com/example/go-commerce/pkg/messaging"
	"github.com/rabbitmq/amqp091-go"

	"github.com/example/go-commerce/services/inventory-service/internal/events"
	"github.com/example/go-commerce/services/inventory-service/internal/logger"
)

type ReservationRepository interface {
	ReserveStockFromOrderCreated(ctx context.Context, env events.Envelope, payload events.OrderCreatedPayload) error
}

type OrderCreatedConsumer struct {
	ch       *amqp091.Channel
	exchange string
	repo     ReservationRepository
	logg     *logger.Logger
	ready    atomic.Bool
}

func NewOrderCreatedConsumer(ch *amqp091.Channel, exchange string, repo ReservationRepository, logg *logger.Logger) *OrderCreatedConsumer {
	return &OrderCreatedConsumer{ch: ch, exchange: exchange, repo: repo, logg: logg}
}

func (c *OrderCreatedConsumer) Run(stop <-chan struct{}) {
	msgs, err := messaging.SetupDurableConsumerWithDLQ(
		c.ch,
		c.exchange,
		"inventory.order.created.v1",
		contracts.RoutingKeyOrderCreated,
		"inventory-consumer",
	)
	if err != nil {
		c.logg.Error("consumer_setup_failed", map[string]any{"error": err.Error()})
		c.ready.Store(false)
		return
	}
	c.ready.Store(true)

	for {
		select {
		case <-stop:
			return
		case m, ok := <-msgs:
			if !ok {
				time.Sleep(250 * time.Millisecond)
				continue
			}

			var env events.Envelope
			if err := json.Unmarshal(m.Body, &env); err != nil {
				_ = m.Nack(false, false)
				continue
			}

			payloadRaw, _ := json.Marshal(env.Payload)
			var payload events.OrderCreatedPayload
			if err := json.Unmarshal(payloadRaw, &payload); err != nil {
				_ = m.Nack(false, false)
				continue
			}
			c.logg.Info("order_created_received", map[string]any{"correlation_id": env.CorrelationID, "event_id": env.EventID})

			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			err := c.repo.ReserveStockFromOrderCreated(ctx, env, payload)
			cancel()
			if err != nil {
				_ = m.Nack(false, true)
				continue
			}
			_ = m.Ack(false)
		}
	}
}

func (c *OrderCreatedConsumer) IsReady() bool {
	return c.ready.Load()
}

