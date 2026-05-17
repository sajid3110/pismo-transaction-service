package transaction

import (
	"time"

	"github.com/shopspring/decimal"
)

// Transaction is the GORM model for financial transactions.
type Transaction struct {
	TransactionID   string          `gorm:"column:transaction_id;primaryKey;size:36"`
	AccountID       string          `gorm:"column:account_id;size:36;not null;index"`
	OperationTypeID int             `gorm:"column:operation_type_id;not null"`
	Amount          decimal.Decimal `gorm:"column:amount;type:decimal(15,2);not null"`
	EventDate       time.Time       `gorm:"column:event_date;not null"`
	CreatedAt       time.Time       `gorm:"column:created_at;autoCreateTime"`
}

// TableName returns the transactions table name.
func (Transaction) TableName() string {
	return "transactions"
}

// OperationType is the GORM model for operation type reference data.
type OperationType struct {
	OperationTypeID int    `gorm:"column:operation_type_id;primaryKey"`
	Name            string `gorm:"column:name;size:64;not null"`
	SignRule        string `gorm:"column:sign_rule;size:16;not null"`
}

// TableName returns the operation_types table name.
func (OperationType) TableName() string {
	return "operation_types"
}
