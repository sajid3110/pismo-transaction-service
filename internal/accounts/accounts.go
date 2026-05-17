package accounts

import (
	"context"

	"github.com/google/uuid"

	accountdomain "visa/internal/domain/account"
	apperrors "visa/internal/errors"
)

// Service handles account business logic.
type Service struct {
	repo Repository
}

// NewService creates an account service.
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// Create creates a new account from a validated request DTO.
func (s *Service) Create(ctx context.Context, req accountdomain.CreateAccountRequest) (*accountdomain.Account, error) {
	account := &accountdomain.Account{
		AccountID:      uuid.NewString(),
		DocumentNumber: req.DocumentNumber,
	}
	if err := s.repo.Create(ctx, account); err != nil {
		return nil, err
	}
	return account, nil
}

// Get returns an account by ID.
func (s *Service) Get(ctx context.Context, accountID string) (*accountdomain.Account, error) {
	acc, err := s.repo.GetByID(ctx, accountID)
	if err != nil {
		if apperrors.IsNotFound(err) {
			return nil, apperrors.ErrNotFound
		}
		return nil, err
	}
	return acc, nil
}
