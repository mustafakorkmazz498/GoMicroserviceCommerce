# Go Microservice Commerce (Monorepo)

Bu repo event-driven commerce demo sistemidir.

## Services

- `order-service`
- `inventory-service`
- `payment-mock`
- `shipping-service`

## Infrastructure

- RabbitMQ (topic exchange: `ecommerce.events`)
- Optional DLQ exchange: `ecommerce.dlx`
- Redis
- PostgreSQL (service DBs: `order_db`, `inventory_db`, `payment_db`, `shipping_db`)

## Quick Start (Demo)

1) Build and start infra + services:

```bash
docker compose up -d --build
```

2) Run migrations:

```bash
docker compose --profile tools up migrate-order migrate-inventory migrate-payment migrate-shipping
```

3) Seed inventory and create order:

```bash
curl -X POST http://localhost:8082/seed \
  -H "Content-Type: application/json" \
  -d '{"sku":"SKU-DEMO","qty":10}'

curl -X POST http://localhost:8081/orders \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: demo-1001" \
  -H "X-Request-Id: req-demo-1001" \
  -d '{"customerId":"cust-1","items":[{"sku":"SKU-DEMO","qty":1}],"address":"Istanbul"}'
```

## RabbitMQ Management UI checks

- URL: `http://localhost:15672`
- Credentials: `guest/guest`

Check:
- Exchanges tab:
  - `ecommerce.events`
  - `ecommerce.dlx`
- Queues tab (main + optional DLQ):
  - `inventory.order.created.v1`, `inventory.order.created.v1.dlq`
  - `payment.stock.reserved.v1`, `payment.stock.reserved.v1.dlq`
  - `shipping.payment.approved.v1`, `shipping.payment.approved.v1.dlq`

## Service endpoint list

- order-service (`:8081`)
  - `GET /health`
  - `GET /healthz`
  - `POST /orders`
  - `GET /orders/{id}`

- inventory-service (`:8082`)
  - `GET /health`
  - `GET /healthz`
  - `POST /seed`
  - `GET /stock/{sku}`

- payment-mock (`:8083`)
  - `GET /health`
  - `GET /healthz`
  - `GET /payments/{orderId}`

- shipping-service (`:8084`)
  - `GET /health`
  - `GET /healthz`
  - `GET /shipments/{orderId}`

## Correlation ID behavior

- Incoming `X-Request-Id` on `order-service` is propagated into event envelope `correlation_id`.
- Downstream consumers (`inventory`, `payment`, `shipping`) log `correlation_id` when consuming events.

## Healthcheck behavior

All `/health` and `/healthz` endpoints return:
- service info
- dependency status (`postgres`, `rabbitmq`, and `redis` where applicable)
- `consumer_ready` state for event consumers

## Optional DLQ behavior

Each consumer queue is configured with:
- `x-dead-letter-exchange = ecommerce.dlx`
- `x-dead-letter-routing-key = <original-routing-key>.dlq`

On hard-fail (`Nack(requeue=false)`), message is routed to corresponding `.dlq` queue.

