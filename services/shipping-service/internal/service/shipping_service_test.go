package service

import (
	"context"
	"errors"
	"testing"

	"github.com/example/go-commerce/services/shipping-service/internal/events"
)

type fakeRepo struct {
	err error
}

func (f *fakeRepo) CreateShipmentFromPaymentApproved(ctx context.Context, env events.Envelope, payload events.PaymentApprovedPayload) error {
	return f.err
}

func TestShippingService_Delegates(t *testing.T) {
	svc := NewShippingService(&fakeRepo{})
	err := svc.HandlePaymentApproved(context.Background(), events.Envelope{}, events.PaymentApprovedPayload{OrderID: "o-1"})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
}

func TestShippingService_PropagatesError(t *testing.T) {
	expected := errors.New("db err")
	svc := NewShippingService(&fakeRepo{err: expected})
	err := svc.HandlePaymentApproved(context.Background(), events.Envelope{}, events.PaymentApprovedPayload{OrderID: "o-1"})
	if !errors.Is(err, expected) {
		t.Fatalf("expected %v, got %v", expected, err)
	}
}

