package account

import "time"

// Account is the GORM model for cardholder accounts.
type Account struct {
	AccountID      string    `gorm:"column:account_id;primaryKey;size:36"`
	DocumentNumber string    `gorm:"column:document_number;uniqueIndex;size:32;not null"`
	CreatedAt      time.Time `gorm:"column:created_at;autoCreateTime"`
}

// TableName returns the accounts table name.
func (Account) TableName() string {
	return "accounts"
}
