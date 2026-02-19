# Payment Mock API

## Health

- `GET /healthz`
- Response: `200 OK`

## Event Consumption

- Consumes: `inventory.stock_reserved.v1`
- Behavior:
  - Mock ödeme onayı üretir
  - Payment kaydı DB'ye yazılır
  - Outbox'a `PaymentApproved` yazılır

## Event Publish

- Publishes: `payment.approved.v1`

