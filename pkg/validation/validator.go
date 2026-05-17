package validation

import (
	"reflect"

	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"

	apperrors "visa/internal/errors"
)

var validate = validator.New(validator.WithRequiredStructEnabled())

func init() {
	_ = validate.RegisterValidation("nonzero_decimal", func(fl validator.FieldLevel) bool {
		if fl.Field().Type() != reflect.TypeOf(decimal.Decimal{}) {
			return false
		}
		d, ok := fl.Field().Interface().(decimal.Decimal)
		return ok && !d.IsZero()
	})
}

// Validate runs struct tag validation defined on the model/DTO.
func Validate(s any) error {
	if err := validate.Struct(s); err != nil {
		return apperrors.FromValidator(err)
	}
	return nil
}
