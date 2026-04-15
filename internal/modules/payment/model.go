package payment

import (
	"time"
)

type PaymentStatus string

const (
	PaymentPending PaymentStatus = "PENDING"
	PaymentSuccess PaymentStatus = "SUCCESS"
	PaymentFailed  PaymentStatus = "FAILED"
)

type Payment struct {
	ID              uint          `gorm:"primaryKey" json:"id"`
	OrderID         uint          `gorm:"not null;index" json:"order_id"`
	Amount          float64       `gorm:"type:decimal(10,2);not null" json:"amount"`
	Status          PaymentStatus `gorm:"type:varchar(20);default:PENDING" json:"status"`
	PayTRToken      string        `gorm:"column:pay_tr_token;size:500" json:"-"`
	MerchantOID     string        `gorm:"column:merchant_oid;uniqueIndex;size:100" json:"merchant_oid"`
	TransactionDate *time.Time    `json:"transaction_date,omitempty"`
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`
}
