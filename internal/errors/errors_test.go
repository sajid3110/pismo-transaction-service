package errors

import (
	"errors"
	"testing"

	"github.com/go-playground/validator/v10"
)

func TestValidation(t *testing.T) {
	err := Validation("bad field")
	if !IsValidation(err) {
		t.Fatal("expected validation error")
	}
}

func TestFromValidator(t *testing.T) {
	type sample struct {
		Name string `validate:"required"`
	}
	v := validator.New()
	err := v.Struct(sample{})
	if err == nil {
		t.Fatal("expected validation error")
	}
	mapped := FromValidator(err)
	if !IsValidation(mapped) {
		t.Fatalf("got %v", mapped)
	}
}

func TestIsNotFound(t *testing.T) {
	if !IsNotFound(ErrNotFound) {
		t.Fatal("expected not found")
	}
	if !IsNotFound(ErrAccountNotFound) {
		t.Fatal("expected account not found")
	}
	if IsNotFound(ErrValidation) {
		t.Fatal("unexpected validation as not found")
	}
}

func TestIsConflict(t *testing.T) {
	if !IsConflict(ErrConflict) {
		t.Fatal("expected conflict")
	}
	if IsConflict(errors.New("other")) {
		t.Fatal("unexpected conflict")
	}
}
