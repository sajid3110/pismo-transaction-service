package validation

import (
	"testing"

	"github.com/shopspring/decimal"

	apperrors "visa/internal/errors"
)

func TestValidate_Required(t *testing.T) {
	type sample struct {
		Name string `validate:"required"`
	}
	err := Validate(sample{})
	if !apperrors.IsValidation(err) {
		t.Fatalf("got %v", err)
	}
}

func TestValidate_NonzeroDecimal(t *testing.T) {
	type sample struct {
		Amount decimal.Decimal `validate:"nonzero_decimal"`
	}
	if err := Validate(sample{Amount: decimal.NewFromInt(10)}); err != nil {
		t.Fatal(err)
	}
	err := Validate(sample{Amount: decimal.Zero})
	if !apperrors.IsValidation(err) {
		t.Fatalf("got %v", err)
	}
}

func TestValidate_UUID(t *testing.T) {
	type sample struct {
		ID string `validate:"uuid"`
	}
	if err := Validate(sample{ID: "550e8400-e29b-41d4-a716-446655440000"}); err != nil {
		t.Fatal(err)
	}
	err := Validate(sample{ID: "not-uuid"})
	if !apperrors.IsValidation(err) {
		t.Fatalf("got %v", err)
	}
}
