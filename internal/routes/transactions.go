package routes

import (
	"github.com/go-chi/chi/v5"

	"visa/internal/handlers"
)

// RegisterTransactions mounts transaction routes under /v1.
func RegisterTransactions(r chi.Router, deps *handlers.Deps) {
	r.Post("/transactions", deps.Transactions.Create)
}
