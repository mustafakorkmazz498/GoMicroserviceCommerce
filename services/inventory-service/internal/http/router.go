package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/example/go-commerce/services/inventory-service/internal/config"
	"github.com/example/go-commerce/services/inventory-service/internal/handlers"
	"github.com/example/go-commerce/services/inventory-service/internal/http/middleware"
	"github.com/example/go-commerce/services/inventory-service/internal/logger"
)

func NewRouter(cfg config.Config, logg *logger.Logger) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logging(logg))
	r.Use(middleware.Recovery(logg))
	r.Use(middleware.Timeout(cfg.HTTPReadTimeout))
	return r
}

func RegisterRoutes(r *chi.Mux, health *handlers.HealthHandler, stock *handlers.StockHandler) {
	r.Get("/health", health.Health)
	r.Get("/healthz", health.Health)
	r.Get("/stock/{sku}", stock.GetStock)
	r.Post("/seed", stock.Seed)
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

