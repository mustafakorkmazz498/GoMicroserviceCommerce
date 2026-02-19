package service

import (
	"context"
	"errors"
	"testing"

	"github.com/example/go-commerce/services/payment-mock/internal/events"
)

type fakeRepo struct {
	err error
}

func (f *fakeRepo) ApprovePaymentFromStockReserved(ctx context.Context, env events.Envelope, payload events.StockReservedPayload) error {
	return f.err
}

func TestPaymentService_Delegates(t *testing.T) {
	svc := NewPaymentService(&fakeRepo{})
	err := svc.HandleStockReserved(context.Background(), events.Envelope{}, events.StockReservedPayload{OrderID: "o-1"})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
}

func TestPaymentService_PropagatesError(t *testing.T) {
	expected := errors.New("db err")
	svc := NewPaymentService(&fakeRepo{err: expected})
	err := svc.HandleStockReserved(context.Background(), events.Envelope{}, events.StockReservedPayload{OrderID: "o-1"})
	if !errors.Is(err, expected) {
		t.Fatalf("expected %v, got %v", expected, err)
	}
}

