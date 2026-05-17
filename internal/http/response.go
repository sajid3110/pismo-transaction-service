package http

import (
	"encoding/json"
	"net/http"

	apperrors "visa/internal/errors"

	"go.uber.org/zap"
)

// ErrorResponse is a standard API error payload.
type ErrorResponse struct {
	Error string `json:"error"`
}

// ErrorResponseBody is referenced by Swagger annotations.
type ErrorResponseBody = ErrorResponse

// WriteJSON writes a JSON response with the given status code.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteError maps domain errors to HTTP responses.
func WriteError(w http.ResponseWriter, log *zap.Logger, err error) {
	switch {
	case apperrors.IsNotFound(err):
		WriteJSON(w, http.StatusNotFound, ErrorResponse{Error: err.Error()})
	case apperrors.IsValidation(err):
		WriteJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
	case apperrors.IsConflict(err):
		WriteJSON(w, http.StatusConflict, ErrorResponse{Error: "document_number already exists"})
	default:
		if err == apperrors.ErrInvalidJSON {
			WriteJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
			return
		}
		if log != nil {
			log.Error("internal error", zap.Error(err))
		}
		WriteJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "internal server error"})
	}
}
