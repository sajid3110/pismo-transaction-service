package accounts

import (
	"context"
	"errors"
	"fmt"

	accountdomain "visa/internal/domain/account"
	"visa/internal/db"
	apperrors "visa/internal/errors"

	"gorm.io/gorm"
)

// Repository defines account persistence operations.
type Repository interface {
	Create(ctx context.Context, account *accountdomain.Account) error
	GetByID(ctx context.Context, accountID string) (*accountdomain.Account, error)
	Exists(ctx context.Context, accountID string) (bool, error)
}

// GORMRepository implements Repository using GORM.
type GORMRepository struct {
	db *gorm.DB
}

// NewRepository creates a GORM-backed account repository.
func NewRepository(db *gorm.DB) Repository {
	return &GORMRepository{db: db}
}

// Create inserts a new account.
func (r *GORMRepository) Create(ctx context.Context, account *accountdomain.Account) error {
	if err := r.db.WithContext(ctx).Create(account).Error; err != nil {
		if mapped := db.MapError(err); errors.Is(mapped, apperrors.ErrConflict) {
			return mapped
		}
		return fmt.Errorf("create account: %w", err)
	}
	return nil
}

// GetByID returns an account by ID.
func (r *GORMRepository) GetByID(ctx context.Context, accountID string) (*accountdomain.Account, error) {
	var a accountdomain.Account
	err := r.db.WithContext(ctx).First(&a, "account_id = ?", accountID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperrors.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get account: %w", err)
	}
	return &a, nil
}

// Exists returns true when the account exists.
func (r *GORMRepository) Exists(ctx context.Context, accountID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&accountdomain.Account{}).
		Where("account_id = ?", accountID).Count(&count).Error
	if err != nil {
		return false, fmt.Errorf("account exists: %w", err)
	}
	return count > 0, nil
}
