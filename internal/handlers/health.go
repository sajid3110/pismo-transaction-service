package handlers

import (
	"context"
	"net/http"
	"time"

	healthdomain "visa/internal/domain/health"
	"visa/internal/db"
	httppkg "visa/internal/http"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// HealthHandler serves the health endpoint.
type HealthHandler struct {
	log *zap.Logger
	db  *gorm.DB
}

// NewHealthHandler creates a HealthHandler.
func NewHealthHandler(log *zap.Logger, gdb *gorm.DB) *HealthHandler {
	return &HealthHandler{log: log, db: gdb}
}

// Check godoc
// @Summary      Health check
// @Description  Returns service health and database connectivity
// @Tags         health
// @Produce      json
// @Success      200  {object}  health.Response
// @Failure      503  {object}  health.Response
// @Router       /health [get]
func (h *HealthHandler) Check(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	dbOK := db.Ping(ctx, h.db) == nil
	if !dbOK {
		h.log.Warn("health db ping failed")
	}

	resp, code := healthdomain.NewResponse(dbOK)
	httppkg.WriteJSON(w, code, resp)
}
