package transactions

import (
	"context"
	"errors"
	"fmt"

	transactiondomain "visa/internal/domain/transaction"
	apperrors "visa/internal/errors"

	"gorm.io/gorm"
)

// Repository defines transaction persistence operations.
type Repository interface {
	Create(ctx context.Context, tx *transactiondomain.Transaction) error
	GetByID(ctx context.Context, transactionID string) (*transactiondomain.Transaction, error)
	OperationTypeExists(ctx context.Context, operationTypeID int) (bool, error)
}

// GORMRepository implements Repository using GORM.
type GORMRepository struct {
	db *gorm.DB
}

// NewRepository creates a GORM-backed transaction repository.
func NewRepository(db *gorm.DB) Repository {
	return &GORMRepository{db: db}
}

// Create inserts a new transaction.
func (r *GORMRepository) Create(ctx context.Context, tx *transactiondomain.Transaction) error {
	if err := r.db.WithContext(ctx).Create(tx).Error; err != nil {
		return fmt.Errorf("create transaction: %w", err)
	}
	return nil
}

// GetByID returns a transaction by ID.
func (r *GORMRepository) GetByID(ctx context.Context, transactionID string) (*transactiondomain.Transaction, error) {
	var t transactiondomain.Transaction
	err := r.db.WithContext(ctx).First(&t, "transaction_id = ?", transactionID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperrors.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get transaction: %w", err)
	}
	return &t, nil
}

// OperationTypeExists returns true when the operation type is valid.
func (r *GORMRepository) OperationTypeExists(ctx context.Context, operationTypeID int) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&transactiondomain.OperationType{}).
		Where("operation_type_id = ?", operationTypeID).Count(&count).Error
	if err != nil {
		return false, fmt.Errorf("operation type exists: %w", err)
	}
	return count > 0, nil
}
