# Event Sözleşmeleri (v1)

## RabbitMQ Topology

- Exchange (topic): `ecommerce.events`
- Durable queue’lar:
  - `inventory.order.created.v1` (bind: `order.created.v1`)
  - `payment.stock.reserved.v1` (bind: `inventory.stock_reserved.v1`)
  - `shipping.payment.approved.v1` (bind: `payment.approved.v1`)
- DLQ: opsiyonel (bu iterasyonda aktif değil)

## Ortak Envelope

```json
{
  "event_id": "uuid",
  "event_type": "OrderCreated.v1",
  "event_version": "v1",
  "occurred_at": "2026-02-17T12:00:00Z",
  "correlation_id": "request-id",
  "causation_id": "previous-event-or-request-id",
  "producer": "order-service",
  "payload": {}
}
```

Not: Geriye uyumluluk için bazı servisler `source` alanını da iletebilir.

## Event Type'lar

- `OrderCreated.v1`
- `StockReserved.v1`
- `PaymentApproved.v1`
- `ShipmentCreated.v1`

## Routing Keys

- `order.created.v1`
- `inventory.stock_reserved.v1`
- `payment.approved.v1`
- `shipping.created.v1`

## Payload Şemaları

### OrderCreated.v1

```json
{
  "order_id": "uuid",
  "customer_id": "cust-1",
  "total_amount": 120.50,
  "status": "CREATED"
}
```

### StockReserved.v1

```json
{
  "order_id": "uuid",
  "sku": "default-sku",
  "qty": 1,
  "status": "RESERVED"
}
```

### PaymentApproved.v1

```json
{
  "order_id": "uuid",
  "status": "APPROVED",
  "amount": 100.00
}
```

### ShipmentCreated.v1

```json
{
  "order_id": "uuid",
  "shipment_id": "uuid",
  "status": "CREATED"
}
```

