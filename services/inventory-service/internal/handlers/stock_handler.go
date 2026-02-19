package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/example/go-commerce/services/inventory-service/internal/repository"
	"github.com/example/go-commerce/services/inventory-service/internal/service"
)

type StockHandler struct {
	service *service.StockService
}

func NewStockHandler(svc *service.StockService) *StockHandler {
	return &StockHandler{service: svc}
}

func (h *StockHandler) GetStock(w http.ResponseWriter, r *http.Request) {
	sku := chi.URLParam(r, "sku")
	item, err := h.service.GetStockBySKU(r.Context(), sku)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "stock not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "internal error"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"sku":          item.SKU,
		"availableQty": item.AvailableQty,
		"reservedQty":  item.ReservedQty,
	})
}

func (h *StockHandler) Seed(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SKU string `json:"sku"`
		Qty int    `json:"qty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid json"})
		return
	}

	if err := h.service.SeedStock(r.Context(), req.SKU, req.Qty); err != nil {
		if errors.Is(err, repository.ErrInvalidPayload) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid payload"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "internal error"})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{"status": "seeded", "sku": req.SKU, "qty": req.Qty})
}

