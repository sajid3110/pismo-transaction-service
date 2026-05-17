package transactions

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"visa/internal/accounts"
	accountdomain "visa/internal/domain/account"
	transactiondomain "visa/internal/domain/transaction"
	apperrors "visa/internal/errors"
)

type mockAccountsRepo struct {
	exists bool
	err    error
}

func (m *mockAccountsRepo) Create(context.Context, *accountdomain.Account) error { return nil }
func (m *mockAccountsRepo) GetByID(context.Context, string) (*accountdomain.Account, error) {
	return nil, nil
}
func (m *mockAccountsRepo) Exists(context.Context, string) (bool, error) {
	return m.exists, m.err
}

type mockTxRepo struct {
	opExists bool
	createFn func(ctx context.Context, tx *transactiondomain.Transaction) error
}

func (m *mockTxRepo) Create(ctx context.Context, tx *transactiondomain.Transaction) error {
	if m.createFn != nil {
		return m.createFn(ctx, tx)
	}
	return nil
}

func (m *mockTxRepo) GetByID(context.Context, string) (*transactiondomain.Transaction, error) {
	return nil, nil
}

func (m *mockTxRepo) OperationTypeExists(context.Context, int) (bool, error) {
	return m.opExists, nil
}

var _ accounts.Repository = (*mockAccountsRepo)(nil)

func TestService_Create_AccountNotFound(t *testing.T) {
	svc := NewService(&mockAccountsRepo{exists: false}, &mockTxRepo{opExists: true})

	_, err := svc.Create(context.Background(), transactiondomain.CreateTransactionRequest{
		AccountID:       "550e8400-e29b-41d4-a716-446655440000",
		OperationTypeID: 1,
		Amount:          decimal.NewFromInt(10),
		EventDate:       ptrTime(time.Now()),
	})
	if !errors.Is(err, apperrors.ErrAccountNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestService_Create_InvalidOperationType(t *testing.T) {
	svc := NewService(&mockAccountsRepo{exists: true}, &mockTxRepo{opExists: false})

	_, err := svc.Create(context.Background(), transactiondomain.CreateTransactionRequest{
		AccountID:       "550e8400-e29b-41d4-a716-446655440000",
		OperationTypeID: 1,
		Amount:          decimal.NewFromInt(10),
		EventDate:       ptrTime(time.Now()),
	})
	if !errors.Is(err, apperrors.ErrValidation) {
		t.Fatalf("got %v", err)
	}
}

func TestService_Create_Success(t *testing.T) {
	var saved *transactiondomain.Transaction
	svc := NewService(
		&mockAccountsRepo{exists: true},
		&mockTxRepo{
			opExists: true,
			createFn: func(_ context.Context, tx *transactiondomain.Transaction) error {
				saved = tx
				return nil
			},
		},
	)

	evt := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	got, err := svc.Create(context.Background(), transactiondomain.CreateTransactionRequest{
		AccountID:       "550e8400-e29b-41d4-a716-446655440000",
		OperationTypeID: 1,
		Amount:          decimal.NewFromInt(50),
		EventDate:       &evt,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !got.Amount.Equal(decimal.NewFromInt(-50)) {
		t.Fatalf("amount = %s", got.Amount)
	}
	if saved == nil || saved.TransactionID == "" {
		t.Fatal("expected persisted transaction")
	}
}

func ptrTime(t time.Time) *time.Time { return &t }
