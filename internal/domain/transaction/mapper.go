package transaction

import (
	"time"

	"github.com/shopspring/decimal"
)

// ToTransactionResponse maps a domain model to an API response DTO.
func ToTransactionResponse(t *Transaction) TransactionResponse {
	return TransactionResponse{
		TransactionID:   t.TransactionID,
		AccountID:       t.AccountID,
		OperationTypeID: t.OperationTypeID,
		Amount:          t.Amount,
		EventDate:       t.EventDate.UTC().Format(time.RFC3339),
		CreatedAt:       t.CreatedAt.UTC().Format(time.RFC3339),
	}
}

// ToModel builds a persistence model from validated request fields.
func ToModel(transactionID string, req CreateTransactionRequest, amount decimal.Decimal) *Transaction {
	return &Transaction{
		TransactionID:   transactionID,
		AccountID:       req.AccountID,
		OperationTypeID: req.OperationTypeID,
		Amount:          amount,
		EventDate:       *req.EventDate,
	}
}
