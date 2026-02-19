package repository

import (
	"context"
	"testing"
	"time"

	"github.com/example/go-commerce/services/payment-mock/internal/events"
)

type fakeDeduper struct {
	seen map[string]struct{}
}

func (d *fakeDeduper) Process(eventID string) bool {
	if _, ok := d.seen[eventID]; ok {
		return false
	}
	d.seen[eventID] = struct{}{}
	return true
}

type fakeStore struct {
	count int
}

func (s *fakeStore) CreatePayment() {
	s.count++
}

func processStockReserved(d *fakeDeduper, s *fakeStore, env events.Envelope) {
	if !d.Process(env.EventID) {
		return
	}
	s.CreatePayment()
}

func TestDedupe_SameStockReservedProcessedOnce(t *testing.T) {
	d := &fakeDeduper{seen: map[string]struct{}{}}
	s := &fakeStore{}

	env := events.Envelope{EventID: "evt-dup-1", OccurredAt: time.Now().UTC()}
	processStockReserved(d, s, env)
	processStockReserved(d, s, env)

	if s.count != 1 {
		t.Fatalf("expected one payment creation, got %d", s.count)
	}

	_ = context.Background()
}

