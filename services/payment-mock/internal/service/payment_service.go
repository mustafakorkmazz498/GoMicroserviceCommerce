package service

import (
	"context"
	"time"

	"github.com/example/go-commerce/services/payment-mock/internal/events"
)

type PaymentRepository interface {
	ApprovePaymentFromStockReserved(ctx context.Context, env events.Envelope, payload events.StockReservedPayload) error
	GetPaymentByOrderID(ctx context.Context, orderID string) (string, time.Time, error)
}

type PaymentService struct {
	repo PaymentRepository
}

func NewPaymentService(repo PaymentRepository) *PaymentService {
	return &PaymentService{repo: repo}
}

func (s *PaymentService) HandleStockReserved(ctx context.Context, env events.Envelope, payload events.StockReservedPayload) error {
	return s.repo.ApprovePaymentFromStockReserved(ctx, env, payload)
}

func (s *PaymentService) GetPaymentByOrderID(ctx context.Context, orderID string) (string, time.Time, error) {
	return s.repo.GetPaymentByOrderID(ctx, orderID)
}

