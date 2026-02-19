package service

import (
	"context"
	"errors"
	"testing"

	"github.com/example/go-commerce/services/order-service/internal/domain"
)

type fakeRepo struct {
	ord     domain.Order
	created bool
	err     error
}

func (f *fakeRepo) CreateOrderWithOutbox(ctx context.Context, idempotencyKey string, customerID string, items []domain.OrderItem, address string, correlationID string) (domain.Order, bool, error) {
	return f.ord, f.created, f.err
}

func (f *fakeRepo) GetOrderByID(ctx context.Context, orderID string) (domain.Order, error) {
	return f.ord, f.err
}

func TestCreateOrder_Validation(t *testing.T) {
	svc := NewOrderService(&fakeRepo{})
	_, err := svc.CreateOrder(context.Background(), CreateOrderRequest{CustomerID: "", Address: "a", Items: []CreateOrderItemInput{{SKU: "sku", Qty: 1}}}, "idem-1", "req-1")
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
}

func TestCreateOrder_IdempotentReplay(t *testing.T) {
	svc := NewOrderService(&fakeRepo{
		ord:     domain.Order{ID: "o-1", CustomerID: "c-1", Status: "CREATED"},
		created: false,
	})

	res, err := svc.CreateOrder(context.Background(), CreateOrderRequest{CustomerID: "c-1", Address: "a", Items: []CreateOrderItemInput{{SKU: "sku", Qty: 1}}}, "idem-1", "req-1")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if res.NewlyCreated {
		t.Fatalf("expected idempotent replay (not newly created)")
	}
	if res.Order.ID != "o-1" {
		t.Fatalf("unexpected order id: %s", res.Order.ID)
	}
}

