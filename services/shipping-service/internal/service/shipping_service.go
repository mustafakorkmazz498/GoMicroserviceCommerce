package service

import (
	"context"
	"time"

	"github.com/example/go-commerce/services/shipping-service/internal/events"
)

type ShippingRepository interface {
	CreateShipmentFromPaymentApproved(ctx context.Context, env events.Envelope, payload events.PaymentApprovedPayload) error
	GetShipmentByOrderID(ctx context.Context, orderID string) (string, string, time.Time, error)
}

type ShippingService struct {
	repo ShippingRepository
}

func NewShippingService(repo ShippingRepository) *ShippingService {
	return &ShippingService{repo: repo}
}

func (s *ShippingService) HandlePaymentApproved(ctx context.Context, env events.Envelope, payload events.PaymentApprovedPayload) error {
	return s.repo.CreateShipmentFromPaymentApproved(ctx, env, payload)
}

func (s *ShippingService) GetShipmentByOrderID(ctx context.Context, orderID string) (string, string, time.Time, error) {
	return s.repo.GetShipmentByOrderID(ctx, orderID)
}

