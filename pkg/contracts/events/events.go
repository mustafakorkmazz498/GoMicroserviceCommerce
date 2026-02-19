package events

import "time"

const (
	ExchangeEcommerceEvents = "ecommerce.events"
	ExchangeEcommerceDLX    = "ecommerce.dlx"

	EventVersionV1 = "v1"

	EventTypeOrderCreatedV1    = "OrderCreated.v1"
	EventTypeStockReservedV1   = "StockReserved.v1"
	EventTypePaymentApprovedV1 = "PaymentApproved.v1"
	EventTypeShipmentCreatedV1 = "ShipmentCreated.v1"

	RoutingKeyOrderCreated    = "order.created.v1"
	RoutingKeyStockReserved   = "inventory.stock_reserved.v1"
	RoutingKeyPaymentApproved = "payment.approved.v1"
	RoutingKeyShipmentCreated = "shipping.created.v1"
)

type Envelope struct {
	EventID       string    `json:"event_id"`
	EventType     string    `json:"event_type"`
	EventVersion  string    `json:"event_version"`
	OccurredAt    time.Time `json:"occurred_at"`
	CorrelationID string    `json:"correlation_id"`
	CausationID   string    `json:"causation_id"`
	Producer      string    `json:"producer"`
	Source        string    `json:"source,omitempty"`
	Payload       any       `json:"payload"`
}

type OrderCreated struct {
	OrderID    string             `json:"order_id"`
	CustomerID string             `json:"customer_id"`
	Items      []OrderCreatedItem `json:"items"`
	Address    string             `json:"address"`
	Status     string             `json:"status"`
}

type OrderCreatedItem struct {
	SKU string `json:"sku"`
	Qty int    `json:"qty"`
}

type StockReserved struct {
	OrderID string `json:"order_id"`
	SKU     string `json:"sku"`
	Qty     int    `json:"qty"`
	Items   []OrderCreatedItem `json:"items,omitempty"`
	Status  string `json:"status"`
}

type PaymentApproved struct {
	OrderID string  `json:"order_id"`
	Status  string  `json:"status"`
	Amount  float64 `json:"amount"`
}

type ShipmentCreated struct {
	OrderID    string `json:"order_id"`
	ShipmentID string `json:"shipment_id"`
	Status     string `json:"status"`
}

