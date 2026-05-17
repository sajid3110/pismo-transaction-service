package constants

// Operation type identifiers.
const (
	OpNormalPurchase          = 1
	OpPurchaseWithInstallments = 2
	OpWithdrawal              = 3
	OpCreditVoucher           = 4
)

// OperationTypeID bounds (inclusive).
const (
	MinOperationTypeID = OpNormalPurchase
	MaxOperationTypeID = OpCreditVoucher
)

// Health check status values.
const (
	HealthStatusOK       = "ok"
	HealthStatusDegraded = "degraded"
	DBStatusOK           = "ok"
	DBStatusUnavailable  = "unavailable"
)

// API version prefix.
const (
	APIVersionPrefix = "/v1"
)
