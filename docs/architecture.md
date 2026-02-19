# Architecture

## Service Boundaries

### order-service
- Owns order creation API (`POST /orders`) and order query (`GET /orders/{id}`)
- Enforces request idempotency (`Idempotency-Key`)
- Writes `OrderCreated.v1` to outbox in same DB transaction

### inventory-service
- Consumes `OrderCreated.v1`
- Reserves stock in Postgres + stores reservation snapshot in Redis (`reservation:<orderId>`, TTL=15m)
- Publishes `StockReserved.v1`

### payment-mock
- Consumes `StockReserved.v1`
- Mock-approves payment (`APPROVED`)
- Publishes `PaymentApproved.v1`

### shipping-service
- Consumes `PaymentApproved.v1`
- Creates shipment (`CREATED`)
- Publishes `ShipmentCreated.v1`

## Event Flow

1. Client calls `order-service` create order endpoint.
2. `order-service` emits `OrderCreated.v1` (`order.created.v1`).
3. `inventory-service` consumes and reserves stock, emits `StockReserved.v1` (`inventory.stock_reserved.v1`).
4. `payment-mock` consumes and approves payment, emits `PaymentApproved.v1` (`payment.approved.v1`).
5. `shipping-service` consumes and creates shipment, emits `ShipmentCreated.v1` (`shipping.created.v1`).

RabbitMQ topology:
- Main exchange: `ecommerce.events` (topic)
- Optional dead-letter exchange: `ecommerce.dlx` (topic)

## Idempotency and Dedupe

### API idempotency (order-service)
- Incoming `Idempotency-Key` stored in `idempotency_keys`.
- Repeated request with same key returns same order instead of creating a new one.

### Event dedupe (consumer services)
- `inventory-service`, `payment-mock`, `shipping-service` store processed event IDs in `processed_events`.
- Duplicate deliveries (at-least-once semantics) are ignored safely.
- This prevents double reservation, double payment, and double shipment.

## Outbox Pattern

Each producer service uses transactional outbox:
- Business state change and outbox row are committed in the same DB transaction.
- Background outbox processor reads unpublished rows and publishes to RabbitMQ.
- On publish success, outbox row is marked as published/sent.

Benefits:
- Prevents data/event inconsistency (write succeeded but event lost).
- Supports safe retry with at-least-once delivery expectations.

## Correlation and Observability

- `order-service` maps incoming `X-Request-Id` to event envelope `correlation_id`.
- Downstream consumers log `correlation_id` for end-to-end traceability.
- `/health` and `/healthz` endpoints report dependency status and consumer readiness.

