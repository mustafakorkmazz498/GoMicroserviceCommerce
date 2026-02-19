package subscriber

import (
	"context"
	"testing"

	"github.com/example/go-commerce/services/inventory-service/internal/events"
)

type fakeRepo struct {
	called bool
}

func (f *fakeRepo) ReserveStockFromOrderCreated(ctx context.Context, env events.Envelope, payload events.OrderCreatedPayload) error {
	f.called = true
	return nil
}

func TestCompileContract(t *testing.T) {
	var _ ReservationRepository = &fakeRepo{}
}

