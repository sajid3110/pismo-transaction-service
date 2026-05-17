package account

import "time"

// ToAccountResponse maps a domain model to an API response DTO.
func ToAccountResponse(a *Account) AccountResponse {
	return AccountResponse{
		AccountID:      a.AccountID,
		DocumentNumber: a.DocumentNumber,
		CreatedAt:      a.CreatedAt.UTC().Format(time.RFC3339),
	}
}

// ToGetAccountResponse maps a domain model to an API response DTO.
func ToGetAccountResponse(a *Account) GetAccountResponse {
	return GetAccountResponse{
		AccountID:      a.AccountID,
		DocumentNumber: a.DocumentNumber,
	}
}
