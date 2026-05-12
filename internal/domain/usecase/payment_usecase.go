package usecase

import (
	"context"

	"zaza/internal/domain/entity"
)

// PaymentUsecase defines the contract for payment-related operations
type PaymentUsecase interface {
	// CreateCharge initiates a payment transaction and updates the order
	CreateCharge(ctx context.Context, order *entity.Order, ccTokenID string) error
	
	// HandleWebhook processes incoming Midtrans webhook payloads to update order status
	HandleWebhook(ctx context.Context, payload map[string]interface{}) error

	// RefundOrder memproses pengembalian dana
	RefundOrder(ctx context.Context, orderID int64, reason string) error
}
