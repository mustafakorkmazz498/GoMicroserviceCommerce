package http

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/example/go-commerce/services/payment-mock/internal/config"
	"github.com/example/go-commerce/services/payment-mock/internal/handlers"
	"github.com/example/go-commerce/services/payment-mock/internal/http/middleware"
	"github.com/example/go-commerce/services/payment-mock/internal/logger"
)

func NewRouter(_ config.Config, logg *logger.Logger) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logging(logg))
	r.Use(middleware.Recovery(logg))
	r.Use(middleware.Timeout(5 * time.Second))
	return r
}

func RegisterRoutes(r *chi.Mux, health *handlers.HealthHandler, payment *handlers.PaymentHandler) {
	r.Get("/health", health.Health)
	r.Get("/healthz", health.Health)
	r.Get("/payments/{orderId}", payment.GetPayment)
}

func NewHTTPServer(cfg config.Config, r *chi.Mux) *http.Server {
	return &http.Server{
		Addr:         ":" + cfg.HTTPPort,
		Handler:      r,
		ReadTimeout:  cfg.HTTPReadTimeout,
		WriteTimeout: cfg.HTTPWriteTimeout,
		IdleTimeout:  cfg.HTTPIdleTimeout,
	}
}

