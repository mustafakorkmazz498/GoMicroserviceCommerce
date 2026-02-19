package service

import (
	"context"
	"errors"

	"github.com/example/go-commerce/services/order-service/internal/domain"
)

var ErrValidation = errors.New("validation error")

type CreateOrderRequest struct {
	CustomerID string                 `json:"customerId"`
	Items      []CreateOrderItemInput `json:"items"`
	Address    string                 `json:"address"`
}

type CreateOrderItemInput struct {
	SKU string `json:"sku"`
	Qty int    `json:"qty"`
}

type CreateOrderResult struct {
	Order        domain.Order
	NewlyCreated bool
}

type Repository interface {
	CreateOrderWithOutbox(ctx context.Context, idempotencyKey string, customerID string, items []domain.OrderItem, address string, correlationID string) (domain.Order, bool, error)
	GetOrderByID(ctx context.Context, orderID string) (domain.Order, error)
}

type OrderService struct {
	repo Repository
}

func NewOrderService(repo Repository) *OrderService {
	return &OrderService{repo: repo}
}

func (s *OrderService) CreateOrder(ctx context.Context, req CreateOrderRequest, idempotencyKey, correlationID string) (CreateOrderResult, error) {
	if req.CustomerID == "" || len(req.Items) == 0 || req.Address == "" || idempotencyKey == "" {
		return CreateOrderResult{}, ErrValidation
	}
	for _, it := range req.Items {
		if it.SKU == "" || it.Qty <= 0 {
			return CreateOrderResult{}, ErrValidation
		}
	}

	items := make([]domain.OrderItem, 0, len(req.Items))
	for _, it := range req.Items {
		items = append(items, domain.OrderItem{SKU: it.SKU, Qty: it.Qty})
	}

	ord, created, err := s.repo.CreateOrderWithOutbox(ctx, idempotencyKey, req.CustomerID, items, req.Address, correlationID)
	if err != nil {
		return CreateOrderResult{}, err
	}

	return CreateOrderResult{Order: ord, NewlyCreated: created}, nil
}

func (s *OrderService) GetOrder(ctx context.Context, orderID string) (domain.Order, error) {
	if orderID == "" {
		return domain.Order{}, ErrValidation
	}
	return s.repo.GetOrderByID(ctx, orderID)
}

