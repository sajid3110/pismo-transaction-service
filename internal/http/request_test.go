package http

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	apperrors "visa/internal/errors"
)

func TestDecodeAndValidate_Success(t *testing.T) {
	type body struct {
		Name string `json:"name" validate:"required"`
	}
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(`{"name":"ok"}`))
	var dst body
	if err := DecodeAndValidate(req, &dst); err != nil {
		t.Fatal(err)
	}
	if dst.Name != "ok" {
		t.Fatalf("name = %q", dst.Name)
	}
}

func TestDecodeAndValidate_InvalidJSON(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(`{`))
	var dst struct{}
	err := DecodeAndValidate(req, &dst)
	if err != apperrors.ErrInvalidJSON {
		t.Fatalf("got %v", err)
	}
}

func TestDecodeAndValidate_Validation(t *testing.T) {
	type body struct {
		Name string `json:"name" validate:"required"`
	}
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(`{"name":""}`))
	var dst body
	err := DecodeAndValidate(req, &dst)
	if !apperrors.IsValidation(err) {
		t.Fatalf("got %v", err)
	}
}
