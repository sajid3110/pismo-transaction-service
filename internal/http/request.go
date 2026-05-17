package http

import (
	"encoding/json"
	"net/http"

	apperrors "visa/internal/errors"
	"visa/pkg/validation"
)

// DecodeAndValidate decodes JSON into dst and runs struct tag validation.
func DecodeAndValidate(r *http.Request, dst any) error {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		return apperrors.ErrInvalidJSON
	}
	return validation.Validate(dst)
}
