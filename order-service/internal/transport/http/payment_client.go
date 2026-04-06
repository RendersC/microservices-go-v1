package http

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"order-service/internal/usecase"
)

type HTTPPaymentClient struct {
	client  *http.Client
	baseURL string
}

func NewHTTPPaymentClient(client *http.Client, baseURL string) *HTTPPaymentClient {
	return &HTTPPaymentClient{client: client, baseURL: baseURL}
}

type paymentRequest struct {
	OrderID string `json:"order_id"`
	Amount  int64  `json:"amount"`
}

type paymentResponse struct {
	ID            string `json:"id"`
	OrderID       string `json:"order_id"`
	TransactionID string `json:"transaction_id"`
	Amount        int64  `json:"amount"`
	Status        string `json:"status"`
}

func (c *HTTPPaymentClient) ProcessPayment(orderID string, amount int64) (*usecase.PaymentResult, error) {
	body, err := json.Marshal(paymentRequest{OrderID: orderID, Amount: amount})
	if err != nil {
		return nil, err
	}

	resp, err := c.client.Post(c.baseURL+"/payments", "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("payment service unavailable: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var pr paymentResponse
	if err := json.Unmarshal(respBody, &pr); err != nil {
		return nil, err
	}

	return &usecase.PaymentResult{
		ID:            pr.ID,
		OrderID:       pr.OrderID,
		TransactionID: pr.TransactionID,
		Amount:        pr.Amount,
		Status:        pr.Status,
	}, nil
}
