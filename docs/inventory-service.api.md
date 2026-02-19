# Inventory Service API

## Health

- `GET /healthz`
- Response: `200 OK`

## Event Consumption

- Consumes: `order.created.v1`
- Behavior:
  - Redis üzerinden reservation lock (idempotent)
  - Reservation kaydı DB'ye yazılır
  - Outbox'a `StockReserved` yazılır

## Event Publish

- Publishes: `inventory.stock_reserved.v1`

