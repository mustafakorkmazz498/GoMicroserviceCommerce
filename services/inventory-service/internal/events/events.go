package events

import contracts "github.com/example/go-commerce/pkg/contracts/events"

const (
	EventTypeOrderCreated  = contracts.EventTypeOrderCreatedV1
	EventTypeStockReserved = contracts.EventTypeStockReservedV1
	EventVersionV1         = contracts.EventVersionV1

	RoutingKeyOrderCreated  = contracts.RoutingKeyOrderCreated
	RoutingKeyStockReserved = contracts.RoutingKeyStockReserved
)

type Envelope = contracts.Envelope

type OrderCreatedPayload = contracts.OrderCreated

type OrderCreatedItem = contracts.OrderCreatedItem

type StockReservedPayload = contracts.StockReserved

