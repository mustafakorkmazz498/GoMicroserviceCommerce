# Shipping Service API

## Health

- `GET /healthz`
- Response: `200 OK`

## Event Consumption

- Consumes: `payment.approved.v1`
- Behavior:
  - Shipment kaydı DB'ye yazılır
  - Outbox'a `ShipmentCreated` yazılır

## Event Publish

- Publishes: `shipping.created.v1`

