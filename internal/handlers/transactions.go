package handlers

import (
	"net/http"

	transactiondomain "visa/internal/domain/transaction"
	"visa/internal/transactions"
	httppkg "visa/internal/http"

	"go.uber.org/zap"
)

// TransactionHandler serves transaction HTTP endpoints.
type TransactionHandler struct {
	log *zap.Logger
	svc *transactions.Service
}

// NewTransactionHandler creates a TransactionHandler.
func NewTransactionHandler(log *zap.Logger, svc *transactions.Service) *TransactionHandler {
	return &TransactionHandler{log: log, svc: svc}
}

// Create godoc
// @Summary      Create transaction
// @Description  Creates a transaction with automatic sign rules by operation type
// @Tags         transactions
// @Accept       json
// @Produce      json
// @Param        body  body      transaction.CreateTransactionRequest  true  "Transaction payload"
// @Success      201   {object}  transaction.TransactionResponse
// @Failure      400   {object}  httppkg.ErrorResponseBody
// @Failure      404   {object}  httppkg.ErrorResponseBody
// @Router       /v1/transactions [post]
func (h *TransactionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req transactiondomain.CreateTransactionRequest
	if err := httppkg.DecodeAndValidate(r, &req); err != nil {
		httppkg.WriteError(w, h.log, err)
		return
	}

	tx, err := h.svc.Create(r.Context(), req)
	if err != nil {
		httppkg.WriteError(w, h.log, err)
		return
	}

	httppkg.WriteJSON(w, http.StatusCreated, transactiondomain.ToTransactionResponse(tx))
}
