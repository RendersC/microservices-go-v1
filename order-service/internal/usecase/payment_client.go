package usecase

// PaymentClient is a port for communicating with the Payment Service.
type PaymentClient interface {
	ProcessPayment(orderID string, amount int64) (*PaymentResult, error)
}

type PaymentResult struct {
	ID            string
	OrderID       string
	TransactionID string
	Amount        int64
	Status        string // "Authorized" or "Declined"
}
