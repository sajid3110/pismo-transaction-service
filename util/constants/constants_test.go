package constants

import "testing"

func TestOperationTypeIDs(t *testing.T) {
	if MinOperationTypeID != OpNormalPurchase {
		t.Fatal("min mismatch")
	}
	if MaxOperationTypeID != OpCreditVoucher {
		t.Fatal("max mismatch")
	}
}
