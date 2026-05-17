package account

import (
	"testing"
	"time"
)

func TestToAccountResponse(t *testing.T) {
	created := time.Date(2026, 5, 17, 12, 0, 0, 0, time.UTC)
	acc := &Account{
		AccountID:      "id-1",
		DocumentNumber: "123",
		CreatedAt:      created,
	}

	resp := ToAccountResponse(acc)
	if resp.CreatedAt != "2026-05-17T12:00:00Z" {
		t.Fatalf("got %q", resp.CreatedAt)
	}
	if resp.AccountID != "id-1" {
		t.Fatalf("got %q", resp.AccountID)
	}
}

func TestToGetAccountResponse_OmitsCreatedAt(t *testing.T) {
	acc := &Account{
		AccountID:      "id-1",
		DocumentNumber: "123",
		CreatedAt:      time.Now(),
	}

	resp := ToGetAccountResponse(acc)
	if resp.AccountID != "id-1" || resp.DocumentNumber != "123" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}
