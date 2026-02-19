package service

import (
	"context"

	"github.com/example/go-commerce/services/inventory-service/internal/events"
)

type Locker interface {
	AcquireReservationLock(ctx context.Context, orderID string) (bool, error)
}

type ReservationWriter interface {
	ReserveAndQueueStockReserved(ctx context.Context, env events.Envelope, payload events.OrderCreatedPayload) error
}

type ReservationService struct {
	locker Locker
	writer ReservationWriter
}

func NewReservationService(locker Locker, writer ReservationWriter) *ReservationService {
	return &ReservationService{locker: locker, writer: writer}
}

func (s *ReservationService) ReserveStockFromOrderCreated(ctx context.Context, env events.Envelope, payload events.OrderCreatedPayload) error {
	ok, err := s.locker.AcquireReservationLock(ctx, payload.OrderID)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	return s.writer.ReserveAndQueueStockReserved(ctx, env, payload)
}

