package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/example/go-commerce/services/order-service/internal/config"
	"github.com/example/go-commerce/services/order-service/internal/handlers"
	"github.com/example/go-commerce/services/order-service/internal/http/middleware"
	"github.com/example/go-commerce/services/order-service/internal/logger"
)

func NewRouter(cfg config.Config, logg *logger.Logger) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logging(logg))
	r.Use(middleware.Recovery(logg))
	r.Use(middleware.Timeout(cfg.HTTPHandlerTimeout))
	return r
}

func RegisterRoutes(r *chi.Mux, health *handlers.HealthHandler, order *handlers.OrderHandler) {
	r.Get("/health", health.Health)
	r.Get("/healthz", health.Health)
	r.Post("/orders", order.CreateOrder)
	r.Get("/orders/{orderId}", order.GetOrder)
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

