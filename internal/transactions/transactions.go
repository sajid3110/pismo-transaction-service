package transactions

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"visa/internal/accounts"
	transactiondomain "visa/internal/domain/transaction"
	apperrors "visa/internal/errors"
	"visa/util/constants"
)

// Service handles transaction business logic.
type Service struct {
	accountsRepo accounts.Repository
	repo         Repository
}

// NewService creates a transaction service.
func NewService(accountsRepo accounts.Repository, repo Repository) *Service {
	return &Service{accountsRepo: accountsRepo, repo: repo}
}

// Create validates references, applies sign rules, and persists the transaction.
func (s *Service) Create(ctx context.Context, req transactiondomain.CreateTransactionRequest) (*transactiondomain.Transaction, error) {
	exists, err := s.accountsRepo.Exists(ctx, req.AccountID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, apperrors.ErrAccountNotFound
	}

	opExists, err := s.repo.OperationTypeExists(ctx, req.OperationTypeID)
	if err != nil {
		return nil, err
	}
	if !opExists {
		return nil, apperrors.Validation("invalid operation_type_id")
	}

	normalized, err := NormalizeAmount(req.OperationTypeID, req.Amount)
	if err != nil {
		return nil, err
	}

	NormalizeEventDate(&req)

	tx := transactiondomain.ToModel(uuid.NewString(), req, normalized)
	if err := s.repo.Create(ctx, tx); err != nil {
		return nil, err
	}
	return tx, nil
}

// NormalizeAmount applies operation-type sign rules to the amount.
func NormalizeAmount(operationTypeID int, amount decimal.Decimal) (decimal.Decimal, error) {
	if amount.IsZero() {
		return decimal.Zero, apperrors.Validation("amount must be non-zero")
	}

	abs := amount.Abs()
	switch operationTypeID {
	case constants.OpNormalPurchase, constants.OpPurchaseWithInstallments, constants.OpWithdrawal:
		return abs.Neg(), nil
	case constants.OpCreditVoucher:
		return abs, nil
	default:
		return decimal.Zero, apperrors.Validation("unsupported operation_type_id")
	}
}

// NormalizeEventDate sets EventDate to now when omitted.
func NormalizeEventDate(req *transactiondomain.CreateTransactionRequest) {
	if req.EventDate == nil {
		now := time.Now().UTC()
		req.EventDate = &now
	}
}
