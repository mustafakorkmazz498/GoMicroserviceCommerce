package handlers

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/example/go-commerce/services/payment-mock/internal/repository"
	"github.com/example/go-commerce/services/payment-mock/internal/service"
)

type PaymentHandler struct {
	service *service.PaymentService
}

func NewPaymentHandler(svc *service.PaymentService) *PaymentHandler {
	return &PaymentHandler{service: svc}
}

func (h *PaymentHandler) GetPayment(w http.ResponseWriter, r *http.Request) {
	orderID := chi.URLParam(r, "orderId")
	if orderID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "missing orderId"})
		return
	}

	status, createdAt, err := h.service.GetPaymentByOrderID(r.Context(), orderID)
	if err != nil {
		if errors.Is(err, repository.ErrPaymentNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "payment not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "internal error"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"orderId":   orderID,
		"status":    status,
		"createdAt": createdAt,
	})
}

