package usecase

import (
	"time"

	"order-service/internal/domain"
	"order-service/internal/repository"

	"github.com/google/uuid"
)

type OrderUseCase struct {
	repo          repository.OrderRepository
	paymentClient PaymentClient
}

func NewOrderUseCase(repo repository.OrderRepository, paymentClient PaymentClient) *OrderUseCase {
	return &OrderUseCase{repo: repo, paymentClient: paymentClient}
}

func (uc *OrderUseCase) CreateOrder(customerID, itemName string, amount int64, idempotencyKey string) (*domain.Order, error) {
	if amount <= 0 {
		return nil, domain.ErrInvalidAmount
	}

	// Idempotency check
	if idempotencyKey != "" {
		existing, err := uc.repo.GetByIdempotencyKey(idempotencyKey)
		if err != nil {
			return nil, err
		}
		if existing != nil {
			return existing, nil
		}
	}

	order := &domain.Order{
		ID:         uuid.New().String(),
		CustomerID: customerID,
		ItemName:   itemName,
		Amount:     amount,
		Status:     domain.OrderStatusPending,
		CreatedAt:  time.Now(),
	}

	// Persist the order
	if idempotencyKey != "" {
		if err := uc.repo.CreateWithIdempotencyKey(order, idempotencyKey); err != nil {
			return nil, err
		}
	} else {
		if err := uc.repo.Create(order); err != nil {
			return nil, err
		}
	}

	// Call Payment Service
	result, err := uc.paymentClient.ProcessPayment(order.ID, order.Amount)
	if err != nil {
		// Payment service unavailable — mark as Failed
		_ = uc.repo.UpdateStatus(order.ID, domain.OrderStatusFailed)
		order.Status = domain.OrderStatusFailed
		return order, domain.ErrPaymentUnavailable
	}

	// Update order status based on payment result
	if result.Status == "Authorized" {
		order.Status = domain.OrderStatusPaid
	} else {
		order.Status = domain.OrderStatusFailed
	}
	_ = uc.repo.UpdateStatus(order.ID, order.Status)

	return order, nil
}

func (uc *OrderUseCase) GetStats() (*domain.OrderStats, error) {
	return uc.repo.GetStats()
}

func (uc *OrderUseCase) GetOrder(id string) (*domain.Order, error) {
	return uc.repo.GetByID(id)
}

func (uc *OrderUseCase) CancelOrder(id string) (*domain.Order, error) {
	order, err := uc.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if order.Status != domain.OrderStatusPending {
		return nil, domain.ErrCancelNotAllowed
	}

	order.Status = domain.OrderStatusCancelled
	if err := uc.repo.UpdateStatus(id, domain.OrderStatusCancelled); err != nil {
		return nil, err
	}

	return order, nil
}
