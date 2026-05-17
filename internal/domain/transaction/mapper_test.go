package transaction

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

func TestToTransactionResponse(t *testing.T) {
	evt := time.Date(2026, 5, 17, 10, 0, 0, 0, time.UTC)
	created := time.Date(2026, 5, 17, 12, 0, 0, 0, time.UTC)
	tx := &Transaction{
		TransactionID:   "t1",
		AccountID:       "a1",
		OperationTypeID: 1,
		Amount:          decimal.NewFromInt(-100),
		EventDate:       evt,
		CreatedAt:       created,
	}

	resp := ToTransactionResponse(tx)
	if resp.EventDate != "2026-05-17T10:00:00Z" {
		t.Fatalf("event_date = %q", resp.EventDate)
	}
	if !resp.Amount.Equal(decimal.NewFromInt(-100)) {
		t.Fatalf("amount = %s", resp.Amount)
	}
}

func TestToModel(t *testing.T) {
	evt := time.Date(2026, 5, 17, 10, 0, 0, 0, time.UTC)
	req := CreateTransactionRequest{
		AccountID:       "a1",
		OperationTypeID: 2,
		EventDate:       &evt,
	}
	amount := decimal.NewFromInt(-50)

	tx := ToModel("t1", req, amount)
	if tx.TransactionID != "t1" || !tx.Amount.Equal(amount) {
		t.Fatalf("unexpected model: %+v", tx)
	}
}
