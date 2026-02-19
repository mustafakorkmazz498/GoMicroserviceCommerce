package subscriber

import (
	"context"
	"encoding/json"
	"sync/atomic"
	"time"

	contracts "github.com/example/go-commerce/pkg/contracts/events"
	"github.com/example/go-commerce/pkg/messaging"
	"github.com/rabbitmq/amqp091-go"

	"github.com/example/go-commerce/services/payment-mock/internal/events"
	"github.com/example/go-commerce/services/payment-mock/internal/logger"
)

type PaymentService interface {
	HandleStockReserved(ctx context.Context, env events.Envelope, payload events.StockReservedPayload) error
}

type StockReservedConsumer struct {
	ch       *amqp091.Channel
	exchange string
	service  PaymentService
	logg     *logger.Logger
	ready    atomic.Bool
}

func NewStockReservedConsumer(ch *amqp091.Channel, exchange string, service PaymentService, logg *logger.Logger) *StockReservedConsumer {
	return &StockReservedConsumer{ch: ch, exchange: exchange, service: service, logg: logg}
}

func (c *StockReservedConsumer) Run(stop <-chan struct{}) {
	msgs, err := messaging.SetupDurableConsumerWithDLQ(
		c.ch,
		c.exchange,
		"payment.stock.reserved.v1",
		contracts.RoutingKeyStockReserved,
		"payment-consumer",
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
			var payload events.StockReservedPayload
			if err := json.Unmarshal(payloadRaw, &payload); err != nil {
				_ = m.Nack(false, false)
				continue
			}
			c.logg.Info("stock_reserved_received", map[string]any{"correlation_id": env.CorrelationID, "event_id": env.EventID})

			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			err := c.service.HandleStockReserved(ctx, env, payload)
			cancel()
			if err != nil {
				_ = m.Nack(false, true)
				continue
			}
			_ = m.Ack(false)
		}
	}
}

func (c *StockReservedConsumer) IsReady() bool {
	return c.ready.Load()
}

