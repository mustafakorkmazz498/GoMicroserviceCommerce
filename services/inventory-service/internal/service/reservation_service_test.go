package service

import (
	"context"
	"errors"
	"testing"

	"github.com/example/go-commerce/services/inventory-service/internal/events"
)

type fakeLocker struct {
	ok  bool
	err error
}

func (f *fakeLocker) AcquireReservationLock(ctx context.Context, orderID string) (bool, error) {
	return f.ok, f.err
}

type fakeWriter struct {
	called bool
	err    error
}

func (f *fakeWriter) ReserveAndQueueStockReserved(ctx context.Context, env events.Envelope, payload events.OrderCreatedPayload) error {
	f.called = true
	return f.err
}

func TestReservationService_IdempotentSkip(t *testing.T) {
	w := &fakeWriter{}
	svc := NewReservationService(&fakeLocker{ok: false}, w)

	err := svc.ReserveStockFromOrderCreated(context.Background(), events.Envelope{}, events.OrderCreatedPayload{OrderID: "o-1"})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if w.called {
		t.Fatalf("writer should not be called on duplicate reservation")
	}
}

func TestReservationService_LockError(t *testing.T) {
	expected := errors.New("redis down")
	svc := NewReservationService(&fakeLocker{err: expected}, &fakeWriter{})
	err := svc.ReserveStockFromOrderCreated(context.Background(), events.Envelope{}, events.OrderCreatedPayload{OrderID: "o-1"})
	if !errors.Is(err, expected) {
		t.Fatalf("expected %v, got %v", expected, err)
	}
}

func TestReservationService_ReserveCalled(t *testing.T) {
	w := &fakeWriter{}
	svc := NewReservationService(&fakeLocker{ok: true}, w)
	err := svc.ReserveStockFromOrderCreated(context.Background(), events.Envelope{}, events.OrderCreatedPayload{OrderID: "o-1"})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if !w.called {
		t.Fatalf("writer should be called")
	}
}

