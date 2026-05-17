package handlers

import (
	"visa/internal/accounts"
	"visa/internal/transactions"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Deps holds HTTP handler dependencies.
type Deps struct {
	Log          *zap.Logger
	DB           *gorm.DB
	Accounts     *AccountHandler
	Transactions *TransactionHandler
	Health       *HealthHandler
}

// NewDeps wires handler structs from services.
func NewDeps(log *zap.Logger, gdb *gorm.DB, accountSvc *accounts.Service, txSvc *transactions.Service) *Deps {
	return &Deps{
		Log:          log,
		DB:           gdb,
		Accounts:     NewAccountHandler(log, accountSvc),
		Transactions: NewTransactionHandler(log, txSvc),
		Health:       NewHealthHandler(log, gdb),
	}
}
