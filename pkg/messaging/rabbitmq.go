package messaging

import (
	"context"

	contracts "github.com/example/go-commerce/pkg/contracts/events"
	"github.com/rabbitmq/amqp091-go"
)

func EnsureTopicExchange(ch *amqp091.Channel, exchange string) error {
	return ch.ExchangeDeclare(exchange, "topic", true, false, false, false, nil)
}

func EnsureDefaultExchange(ch *amqp091.Channel) error {
	return EnsureTopicExchange(ch, contracts.ExchangeEcommerceEvents)
}

func EnsureDLX(ch *amqp091.Channel) error {
	return EnsureTopicExchange(ch, contracts.ExchangeEcommerceDLX)
}

func EnsureDLQBinding(ch *amqp091.Channel, queueName, routingKey string) error {
	if err := EnsureDLX(ch); err != nil {
		return err
	}
	dlqName := queueName + ".dlq"
	dlqRoutingKey := routingKey + ".dlq"
	if _, err := ch.QueueDeclare(dlqName, true, false, false, false, nil); err != nil {
		return err
	}
	return ch.QueueBind(dlqName, dlqRoutingKey, contracts.ExchangeEcommerceDLX, false, nil)
}

type Publisher struct {
	ch       *amqp091.Channel
	exchange string
	producer string
}

func NewPublisher(ch *amqp091.Channel, exchange, producer string) *Publisher {
	return &Publisher{ch: ch, exchange: exchange, producer: producer}
}

func (p *Publisher) Publish(ctx context.Context, routingKey string, payload []byte) error {
	return p.ch.PublishWithContext(ctx, p.exchange, routingKey, false, false, amqp091.Publishing{
		ContentType:  "application/json",
		Body:         payload,
		DeliveryMode: amqp091.Persistent,
		Type:         "event",
		AppId:        p.producer,
	})
}

func SetupDurableConsumer(ch *amqp091.Channel, exchange, queueName, routingKey, consumerTag string) (<-chan amqp091.Delivery, error) {
	q, err := ch.QueueDeclare(queueName, true, false, false, false, nil)
	if err != nil {
		return nil, err
	}
	if err = ch.QueueBind(q.Name, routingKey, exchange, false, nil); err != nil {
		return nil, err
	}
	return ch.Consume(q.Name, consumerTag, false, false, false, false, nil)
}

func SetupDurableConsumerWithDLQ(ch *amqp091.Channel, exchange, queueName, routingKey, consumerTag string) (<-chan amqp091.Delivery, error) {
	if err := EnsureDLX(ch); err != nil {
		return nil, err
	}

	dlqName := queueName + ".dlq"
	dlqRoutingKey := routingKey + ".dlq"

	if _, err := ch.QueueDeclare(dlqName, true, false, false, false, nil); err != nil {
		return nil, err
	}
	if err := ch.QueueBind(dlqName, dlqRoutingKey, contracts.ExchangeEcommerceDLX, false, nil); err != nil {
		return nil, err
	}

	q, err := ch.QueueDeclare(queueName, true, false, false, false, amqp091.Table{
		"x-dead-letter-exchange":    contracts.ExchangeEcommerceDLX,
		"x-dead-letter-routing-key": dlqRoutingKey,
	})
	if err != nil {
		return nil, err
	}
	if err = ch.QueueBind(q.Name, routingKey, exchange, false, nil); err != nil {
		return nil, err
	}
	return ch.Consume(q.Name, consumerTag, false, false, false, false, nil)
}

