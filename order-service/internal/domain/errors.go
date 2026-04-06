package domain

import "errors"

var (
	ErrOrderNotFound       = errors.New("order not found")
	ErrInvalidAmount       = errors.New("amount must be greater than 0")
	ErrCancelNotAllowed    = errors.New("only pending orders can be cancelled")
	ErrPaymentUnavailable  = errors.New("payment service unavailable")
	ErrDuplicateOrder      = errors.New("duplicate order detected")
)
