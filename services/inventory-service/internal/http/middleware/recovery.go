package middleware

import (
	"fmt"
	"net/http"

	"github.com/example/go-commerce/services/inventory-service/internal/logger"
)

func Recovery(logg *logger.Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					logg.Error("http_panic_recovered", map[string]any{
						"panic":      fmt.Sprintf("%v", rec),
						"path":       r.URL.Path,
						"method":     r.Method,
						"request_id": RequestIDFromContext(r.Context()),
					})
					http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

