package subscriber

import (
	"context"
	"encoding/json"
	"sync/atomic"
	"time"

	contracts "github.com/example/go-commerce/pkg/contracts/events"
	"github.com/example/go-commerce/pkg/messaging"
	"github.com/rabbitmq/amqp091-go"

	"github.com/example/go-commerce/services/shipping-service/internal/events"
	"github.com/example/go-commerce/services/shipping-service/internal/logger"
)

type ShippingService interface {
	HandlePaymentApproved(ctx context.Context, env events.Envelope, payload events.PaymentApprovedPayload) error
}

type PaymentApprovedConsumer struct {
	ch       *amqp091.Channel
	exchange string
	service  ShippingService
	logg     *logger.Logger
	ready    atomic.Bool
}

func NewPaymentApprovedConsumer(ch *amqp091.Channel, exchange string, service ShippingService, logg *logger.Logger) *PaymentApprovedConsumer {
	return &PaymentApprovedConsumer{ch: ch, exchange: exchange, service: service, logg: logg}
}

func (c *PaymentApprovedConsumer) Run(stop <-chan struct{}) {
	msgs, err := messaging.SetupDurableConsumerWithDLQ(
		c.ch,
		c.exchange,
		"shipping.payment.approved.v1",
		contracts.RoutingKeyPaymentApproved,
		"shipping-consumer",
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
			var payload events.PaymentApprovedPayload
			if err := json.Unmarshal(payloadRaw, &payload); err != nil {
				_ = m.Nack(false, false)
				continue
			}
			c.logg.Info("payment_approved_received", map[string]any{"correlation_id": env.CorrelationID, "event_id": env.EventID})

			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			err := c.service.HandlePaymentApproved(ctx, env, payload)
			cancel()
			if err != nil {
				_ = m.Nack(false, true)
				continue
			}
			_ = m.Ack(false)
		}
	}
}

func (c *PaymentApprovedConsumer) IsReady() bool {
	return c.ready.Load()
}

