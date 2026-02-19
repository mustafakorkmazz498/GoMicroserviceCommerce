package service

import (
	"context"

	"github.com/example/go-commerce/services/inventory-service/internal/domain"
)

type StockRepository interface {
	GetStockBySKU(ctx context.Context, sku string) (domain.StockItem, error)
	SeedStock(ctx context.Context, sku string, qty int) error
}

type StockService struct {
	repo StockRepository
}

func NewStockService(repo StockRepository) *StockService {
	return &StockService{repo: repo}
}

func (s *StockService) GetStockBySKU(ctx context.Context, sku string) (domain.StockItem, error) {
	return s.repo.GetStockBySKU(ctx, sku)
}

func (s *StockService) SeedStock(ctx context.Context, sku string, qty int) error {
	return s.repo.SeedStock(ctx, sku, qty)
}

