package routes

import (
	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	"visa/internal/handlers"

	_ "visa/docs/swagger"
)

// Register mounts all HTTP routes.
func Register(r chi.Router, deps *handlers.Deps) {
	r.Get("/health", deps.Health.Check)
	r.Handle("/metrics", promhttp.Handler())

	r.Route("/v1", func(r chi.Router) {
		RegisterAccounts(r, deps)
		RegisterTransactions(r, deps)
	})

	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))
}

// MetricsDoc documents the metrics endpoint for Swagger generation.
// @Summary      Prometheus metrics
// @Description  Exposes Prometheus metrics in text format
// @Tags         metrics
// @Produce      plain
// @Success      200  {string}  string  "Prometheus metrics payload"
// @Router       /metrics [get]
func MetricsDoc() {}
