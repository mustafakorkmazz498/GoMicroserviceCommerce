package handlers

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/example/go-commerce/services/shipping-service/internal/repository"
	"github.com/example/go-commerce/services/shipping-service/internal/service"
)

type ShipmentHandler struct {
	service *service.ShippingService
}

func NewShipmentHandler(svc *service.ShippingService) *ShipmentHandler {
	return &ShipmentHandler{service: svc}
}

func (h *ShipmentHandler) GetShipment(w http.ResponseWriter, r *http.Request) {
	orderID := chi.URLParam(r, "orderId")
	if orderID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "missing orderId"})
		return
	}

	shipmentID, status, createdAt, err := h.service.GetShipmentByOrderID(r.Context(), orderID)
	if err != nil {
		if errors.Is(err, repository.ErrShipmentNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "shipment not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "internal error"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"orderId":    orderID,
		"shipmentId": shipmentID,
		"status":     status,
		"createdAt":  createdAt,
	})
}

