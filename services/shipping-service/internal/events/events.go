package events

import contracts "github.com/example/go-commerce/pkg/contracts/events"

const (
	EventTypePaymentApproved = contracts.EventTypePaymentApprovedV1
	EventTypeShipmentCreated = contracts.EventTypeShipmentCreatedV1
	EventVersionV1           = contracts.EventVersionV1

	RoutingKeyPaymentApproved = contracts.RoutingKeyPaymentApproved
	RoutingKeyShipmentCreated = contracts.RoutingKeyShipmentCreated
)

type Envelope = contracts.Envelope

type PaymentApprovedPayload = contracts.PaymentApproved

type ShipmentCreatedPayload = contracts.ShipmentCreated

