package domain

import "time"

type Payment struct {
	ID            string
	OrderID       string
	TransactionID string
	Amount        int64 // Amount in cents
	Status        string // "Authorized", "Declined"
	CreatedAt     time.Time
}

const (
	PaymentStatusAuthorized = "Authorized"
	PaymentStatusDeclined   = "Declined"
)

const MaxPaymentAmount int64 = 100000 // 1000 units = $1000.00
