package accounts

import (
	"context"
	"errors"
	"testing"
	"time"

	accountdomain "visa/internal/domain/account"
	apperrors "visa/internal/errors"
)

type mockRepo struct {
	createFn func(ctx context.Context, account *accountdomain.Account) error
	getFn    func(ctx context.Context, accountID string) (*accountdomain.Account, error)
	existsFn func(ctx context.Context, accountID string) (bool, error)
}

func (m *mockRepo) Create(ctx context.Context, account *accountdomain.Account) error {
	return m.createFn(ctx, account)
}

func (m *mockRepo) GetByID(ctx context.Context, accountID string) (*accountdomain.Account, error) {
	return m.getFn(ctx, accountID)
}

func (m *mockRepo) Exists(ctx context.Context, accountID string) (bool, error) {
	return m.existsFn(ctx, accountID)
}

func TestService_Create(t *testing.T) {
	svc := NewService(&mockRepo{
		createFn: func(ctx context.Context, account *accountdomain.Account) error {
			if account.DocumentNumber != "123" {
				t.Fatalf("document_number = %q", account.DocumentNumber)
			}
			return nil
		},
	})

	acc, err := svc.Create(context.Background(), accountdomain.CreateAccountRequest{DocumentNumber: "123"})
	if err != nil {
		t.Fatal(err)
	}
	if acc.AccountID == "" {
		t.Fatal("expected account_id")
	}
}

func TestService_Create_PropagatesConflict(t *testing.T) {
	svc := NewService(&mockRepo{
		createFn: func(context.Context, *accountdomain.Account) error {
			return apperrors.ErrConflict
		},
	})

	_, err := svc.Create(context.Background(), accountdomain.CreateAccountRequest{DocumentNumber: "123"})
	if !errors.Is(err, apperrors.ErrConflict) {
		t.Fatalf("got %v", err)
	}
}

func TestService_Get_NotFound(t *testing.T) {
	svc := NewService(&mockRepo{
		getFn: func(context.Context, string) (*accountdomain.Account, error) {
			return nil, apperrors.ErrNotFound
		},
	})

	_, err := svc.Get(context.Background(), "id")
	if !errors.Is(err, apperrors.ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestService_Get_Success(t *testing.T) {
	want := &accountdomain.Account{
		AccountID:      "id-1",
		DocumentNumber: "999",
		CreatedAt:      time.Now(),
	}
	svc := NewService(&mockRepo{
		getFn: func(context.Context, string) (*accountdomain.Account, error) {
			return want, nil
		},
	})

	got, err := svc.Get(context.Background(), "id-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.AccountID != want.AccountID {
		t.Fatalf("got %q want %q", got.AccountID, want.AccountID)
	}
}
