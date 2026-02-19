package outbox

import (
	"context"

	"github.com/example/go-commerce/pkg/messaging"
	"github.com/rabbitmq/amqp091-go"
)

type RabbitPublisher struct {
	pub *messaging.Publisher
}

func NewRabbitPublisher(ch *amqp091.Channel, exchange, source string) *RabbitPublisher {
	return &RabbitPublisher{pub: messaging.NewPublisher(ch, exchange, source)}
}

func (p *RabbitPublisher) Publish(ctx context.Context, routingKey string, payload []byte) error {
	return p.pub.Publish(ctx, routingKey, payload)
}

