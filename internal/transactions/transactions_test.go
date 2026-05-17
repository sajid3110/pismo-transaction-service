package transactions

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"

	transactiondomain "visa/internal/domain/transaction"
	"visa/util/constants"
)

func TestNormalizeAmount_PurchasesNegative(t *testing.T) {
	cases := []struct {
		op     int
		input  string
		expect string
	}{
		{constants.OpNormalPurchase, "100", "-100"},
		{constants.OpNormalPurchase, "-50", "-50"},
		{constants.OpWithdrawal, "25.5", "-25.5"},
		{constants.OpCreditVoucher, "200", "200"},
		{constants.OpCreditVoucher, "-75", "75"},
	}

	for _, tc := range cases {
		in, _ := decimal.NewFromString(tc.input)
		want, _ := decimal.NewFromString(tc.expect)
		got, err := NormalizeAmount(tc.op, in)
		if err != nil {
			t.Fatalf("op=%d input=%s: %v", tc.op, tc.input, err)
		}
		if !got.Equal(want) {
			t.Fatalf("op=%d input=%s: got %s want %s", tc.op, tc.input, got, want)
		}
	}
}

func TestNormalizeAmount_ZeroRejected(t *testing.T) {
	_, err := NormalizeAmount(constants.OpNormalPurchase, decimal.Zero)
	if err == nil {
		t.Fatal("expected error for zero amount")
	}
}

func TestNormalizeEventDate_DefaultsToNow(t *testing.T) {
	req := transactiondomain.CreateTransactionRequest{}
	before := time.Now().UTC()
	NormalizeEventDate(&req)
	after := time.Now().UTC()

	if req.EventDate == nil {
		t.Fatal("expected EventDate to be set")
	}
	if req.EventDate.Before(before.Add(-time.Second)) || req.EventDate.After(after.Add(time.Second)) {
		t.Fatalf("EventDate %v not within [%v, %v]", *req.EventDate, before, after)
	}
}

func TestNormalizeEventDate_PreservesProvided(t *testing.T) {
	fixed := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	req := transactiondomain.CreateTransactionRequest{EventDate: &fixed}
	NormalizeEventDate(&req)
	if !req.EventDate.Equal(fixed) {
		t.Fatalf("got %v want %v", *req.EventDate, fixed)
	}
}
