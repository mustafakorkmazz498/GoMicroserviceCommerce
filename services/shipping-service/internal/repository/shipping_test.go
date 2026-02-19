package repository

import (
	"testing"
	"time"

	"github.com/example/go-commerce/services/shipping-service/internal/events"
)

type fakeShippingDeduper struct {
	seen map[string]struct{}
}

func (d *fakeShippingDeduper) Process(eventID string) bool {
	if _, ok := d.seen[eventID]; ok {
		return false
	}
	d.seen[eventID] = struct{}{}
	return true
}

type fakeShipmentStore struct {
	count int
}

func (s *fakeShipmentStore) CreateShipment() {
	s.count++
}

func processPaymentApproved(d *fakeShippingDeduper, s *fakeShipmentStore, env events.Envelope) {
	if !d.Process(env.EventID) {
		return
	}
	s.CreateShipment()
}

func TestDedupe_SamePaymentApprovedProcessedOnce(t *testing.T) {
	d := &fakeShippingDeduper{seen: map[string]struct{}{}}
	s := &fakeShipmentStore{}
	env := events.Envelope{EventID: "evt-pay-dup", OccurredAt: time.Now().UTC()}

	processPaymentApproved(d, s, env)
	processPaymentApproved(d, s, env)

	if s.count != 1 {
		t.Fatalf("expected one shipment creation, got %d", s.count)
	}
}

