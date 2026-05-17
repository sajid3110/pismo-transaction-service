package account

// CreateAccountRequest is the HTTP body for POST /v1/accounts.
type CreateAccountRequest struct {
	DocumentNumber string `json:"document_number" validate:"required,min=1,max=32" example:"12345678900"`
}

// AccountResponse is returned by account create endpoint
type AccountResponse struct {
	AccountID      string `json:"account_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	DocumentNumber string `json:"document_number" example:"12345678900"`
	CreatedAt      string `json:"created_at" example:"2026-05-17T12:00:00Z"`
}

// GetAccountPathParams holds path parameters for GET /v1/accounts/{accountId}.
type GetAccountPathParams struct {
	AccountID string `validate:"required,uuid"`
}

// GetAccountResponse is returned by account get endpoint
type GetAccountResponse struct {
	AccountID      string `json:"account_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	DocumentNumber string `json:"document_number" example:"12345678900"`
}
