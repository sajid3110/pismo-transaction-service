package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	accountdomain "visa/internal/domain/account"
	"visa/internal/accounts"
	apperrors "visa/internal/errors"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

type stubAccountRepo struct {
	createFn func(ctx context.Context, a *accountdomain.Account) error
	getFn    func(ctx context.Context, id string) (*accountdomain.Account, error)
}

func (s *stubAccountRepo) Create(ctx context.Context, a *accountdomain.Account) error {
	if s.createFn != nil {
		return s.createFn(ctx, a)
	}
	return nil
}

func (s *stubAccountRepo) GetByID(ctx context.Context, id string) (*accountdomain.Account, error) {
	if s.getFn != nil {
		return s.getFn(ctx, id)
	}
	return nil, apperrors.ErrNotFound
}

func (s *stubAccountRepo) Exists(context.Context, string) (bool, error) { return false, nil }

func TestAccountHandler_Create(t *testing.T) {
	handler := &AccountHandler{
		log: zap.NewNop(),
		svc: accounts.NewService(&stubAccountRepo{
			createFn: func(context.Context, *accountdomain.Account) error { return nil },
		}),
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/accounts", bytes.NewBufferString(`{"document_number":"123"}`))
	handler.Create(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestAccountHandler_Get_Success_NoCreatedAt(t *testing.T) {
	handler := &AccountHandler{
		log: zap.NewNop(),
		svc: accounts.NewService(&stubAccountRepo{
			getFn: func(context.Context, string) (*accountdomain.Account, error) {
				return &accountdomain.Account{AccountID: "id-1", DocumentNumber: "123"}, nil
			},
		}),
	}

	rec := httptest.NewRecorder()
	serveAccountGet(t, handler, rec, "550e8400-e29b-41d4-a716-446655440000")

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
	var body map[string]any
	_ = json.NewDecoder(rec.Body).Decode(&body)
	if _, ok := body["created_at"]; ok {
		t.Fatal("created_at should not be present on GET")
	}
}

func TestAccountHandler_Get_NotFound(t *testing.T) {
	handler := &AccountHandler{
		log: zap.NewNop(),
		svc: accounts.NewService(&stubAccountRepo{
			getFn: func(context.Context, string) (*accountdomain.Account, error) {
				return nil, apperrors.ErrNotFound
			},
		}),
	}

	rec := httptest.NewRecorder()
	serveAccountGet(t, handler, rec, "550e8400-e29b-41d4-a716-446655440000")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status=%d", rec.Code)
	}
}

func TestAccountHandler_Create_Validation(t *testing.T) {
	handler := &AccountHandler{
		log: zap.NewNop(),
		svc: accounts.NewService(&stubAccountRepo{}),
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/accounts", bytes.NewBufferString(`{"document_number":""}`))
	handler.Create(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d", rec.Code)
	}
}

func serveAccountGet(t *testing.T, h *AccountHandler, rec *httptest.ResponseRecorder, accountID string) {
	t.Helper()
	r := chi.NewRouter()
	r.Get("/accounts/{accountId}", h.Get)
	req := httptest.NewRequest(http.MethodGet, "/accounts/"+accountID, nil)
	r.ServeHTTP(rec, req)
}
