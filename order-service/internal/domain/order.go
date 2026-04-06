package domain

import "time"

type Order struct {
	ID         string
	CustomerID string
	ItemName   string
	Amount     int64 // Amount in cents (e.g., 1000 = $10.00)
	Status     string // "Pending", "Paid", "Failed", "Cancelled"
	CreatedAt  time.Time
}

const (
	OrderStatusPending   = "Pending"
	OrderStatusPaid      = "Paid"
	OrderStatusFailed    = "Failed"
	OrderStatusCancelled = "Cancelled"
)

type OrderStats struct {
	Total     int64 `json:"total"`
	Pending   int64 `json:"pending"`
	Paid      int64 `json:"paid"`
	Failed    int   `json:"failed"`
	Cancelled int   `json:"cancelled"`
}
