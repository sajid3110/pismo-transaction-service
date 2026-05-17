package transaction

import (
	"time"

	"github.com/shopspring/decimal"
)

// CreateTransactionRequest is the HTTP body for POST /v1/transactions.
type CreateTransactionRequest struct {
	AccountID       string          `json:"account_id" validate:"required,uuid" example:"550e8400-e29b-41d4-a716-446655440000"`
	OperationTypeID int             `json:"operation_type_id" validate:"required,min=1,max=4" example:"1"`
	Amount          decimal.Decimal `json:"amount" validate:"required,nonzero_decimal" swaggertype:"number" example:"100.50"`
	EventDate       *time.Time      `json:"event_date" validate:"omitempty" example:"2026-05-17T12:00:00Z"`
}

// TransactionResponse is returned by transaction endpoints.
type TransactionResponse struct {
	TransactionID   string          `json:"transaction_id"`
	AccountID       string          `json:"account_id"`
	OperationTypeID int             `json:"operation_type_id"`
	Amount          decimal.Decimal `json:"amount" swaggertype:"number"`
	EventDate       string          `json:"event_date"`
	CreatedAt       string          `json:"created_at"`
}
