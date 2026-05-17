package routes

import (
	"github.com/go-chi/chi/v5"

	"visa/internal/handlers"
)

// RegisterAccounts mounts account routes under /v1.
func RegisterAccounts(r chi.Router, deps *handlers.Deps) {
	r.Post("/accounts", deps.Accounts.Create)
	r.Get("/accounts/{accountId}", deps.Accounts.Get)
}
