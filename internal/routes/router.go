package routes

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"visa/internal/handlers"
	httppkg "visa/internal/http"
	"visa/pkg/observability"
)

// NewRouter builds the HTTP handler with middleware and all routes.
func NewRouter(deps *handlers.Deps) http.Handler {
	r := chi.NewRouter()
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(httppkg.Recoverer(deps.Log))
	r.Use(httppkg.RequestLogger(deps.Log))
	r.Use(observability.PrometheusMiddleware())

	Register(r, deps)

	return otelhttp.NewHandler(r, "transactions-service")
}
