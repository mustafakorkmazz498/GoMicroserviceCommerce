package events

import contracts "github.com/example/go-commerce/pkg/contracts/events"

const (
	EventTypeStockReserved   = contracts.EventTypeStockReservedV1
	EventTypePaymentApproved = contracts.EventTypePaymentApprovedV1
	EventVersionV1           = contracts.EventVersionV1

	RoutingKeyStockReserved   = contracts.RoutingKeyStockReserved
	RoutingKeyPaymentApproved = contracts.RoutingKeyPaymentApproved
)

type Envelope = contracts.Envelope

type StockReservedPayload = contracts.StockReserved

type PaymentApprovedPayload = contracts.PaymentApproved

