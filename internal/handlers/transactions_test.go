package handlers

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"visa/internal/accounts"
	"visa/internal/transactions"
	accountdomain "visa/internal/domain/account"
	transactiondomain "visa/internal/domain/transaction"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type stubTxRepo struct {
	createFn func(ctx context.Context, tx *transactiondomain.Transaction) error
}

func (s *stubTxRepo) Create(ctx context.Context, tx *transactiondomain.Transaction) error {
	if s.createFn != nil {
		return s.createFn(ctx, tx)
	}
	return nil
}

func (s *stubTxRepo) GetByID(context.Context, string) (*transactiondomain.Transaction, error) {
	return nil, nil
}

func (s *stubTxRepo) OperationTypeExists(context.Context, int) (bool, error) { return true, nil }

type stubAccountsRepo struct {
	exists bool
}

func (s *stubAccountsRepo) Create(context.Context, *accountdomain.Account) error { return nil }
func (s *stubAccountsRepo) GetByID(context.Context, string) (*accountdomain.Account, error) {
	return nil, nil
}
func (s *stubAccountsRepo) Exists(context.Context, string) (bool, error) { return s.exists, nil }

func TestTransactionHandler_Create(t *testing.T) {
	handler := &TransactionHandler{
		log: zap.NewNop(),
		svc: transactions.NewService(
			&stubAccountsRepo{exists: true},
			&stubTxRepo{createFn: func(context.Context, *transactiondomain.Transaction) error { return nil }},
		),
	}

	body := `{"account_id":"550e8400-e29b-41d4-a716-446655440000","operation_type_id":1,"amount":100}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/transactions", bytes.NewBufferString(body))
	handler.Create(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestTransactionHandler_Create_WithoutEventDate(t *testing.T) {
	handler := &TransactionHandler{
		log: zap.NewNop(),
		svc: transactions.NewService(
			&stubAccountsRepo{exists: true},
			&stubTxRepo{},
		),
	}

	body := `{"account_id":"550e8400-e29b-41d4-a716-446655440000","operation_type_id":4,"amount":25}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/transactions", bytes.NewBufferString(body))
	handler.Create(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

var _ accounts.Repository = (*stubAccountsRepo)(nil)
var _ = decimal.Zero
var _ = time.Now
