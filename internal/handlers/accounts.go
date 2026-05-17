package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"visa/internal/accounts"
	accountdomain "visa/internal/domain/account"
	httppkg "visa/internal/http"
	"visa/pkg/validation"

	"go.uber.org/zap"
)

// AccountHandler serves account HTTP endpoints.
type AccountHandler struct {
	log *zap.Logger
	svc *accounts.Service
}

// NewAccountHandler creates an AccountHandler.
func NewAccountHandler(log *zap.Logger, svc *accounts.Service) *AccountHandler {
	return &AccountHandler{log: log, svc: svc}
}

// Create godoc
// @Summary      Create account
// @Description  Creates a new cardholder account
// @Tags         accounts
// @Accept       json
// @Produce      json
// @Param        body  body      account.CreateAccountRequest  true  "Account payload"
// @Success      201   {object}  account.AccountResponse
// @Failure      400   {object}  httppkg.ErrorResponseBody
// @Failure      409   {object}  httppkg.ErrorResponseBody
// @Router       /v1/accounts [post]
func (h *AccountHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req accountdomain.CreateAccountRequest
	if err := httppkg.DecodeAndValidate(r, &req); err != nil {
		httppkg.WriteError(w, h.log, err)
		return
	}

	acc, err := h.svc.Create(r.Context(), req)
	if err != nil {
		httppkg.WriteError(w, h.log, err)
		return
	}

	httppkg.WriteJSON(w, http.StatusCreated, accountdomain.ToAccountResponse(acc))
}

// Get godoc
// @Summary      Get account
// @Description  Retrieves account info by account ID
// @Tags         accounts
// @Produce      json
// @Param        accountId  path      string  true  "Account ID"
// @Success      200        {object}  account.GetAccountResponse
// @Failure      400        {object}  httppkg.ErrorResponseBody
// @Failure      404        {object}  httppkg.ErrorResponseBody
// @Router       /v1/accounts/{accountId} [get]
func (h *AccountHandler) Get(w http.ResponseWriter, r *http.Request) {
	params := accountdomain.GetAccountPathParams{
		AccountID: chi.URLParam(r, "accountId"),
	}
	if err := validation.Validate(&params); err != nil {
		httppkg.WriteError(w, h.log, err)
		return
	}

	acc, err := h.svc.Get(r.Context(), params.AccountID)
	if err != nil {
		httppkg.WriteError(w, h.log, err)
		return
	}

	httppkg.WriteJSON(w, http.StatusOK, accountdomain.ToGetAccountResponse(acc))
}
