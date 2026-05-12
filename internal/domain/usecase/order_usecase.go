package usecase

import (
	"context"

	"zaza/internal/domain/entity"
)

// CreateOrderRequest represents the incoming payload to create an order
type CreateOrderRequest struct {
	AddressID         int64   `json:"address_id" validate:"required"`
	ShippingService   string  `json:"shipping_service" validate:"required"`
	PaymentMethod     string  `json:"payment_method" validate:"required"`
	CreditCardTokenID string  `json:"credit_card_token_id,omitempty"`
	// ShippingCost adalah biaya pengiriman yang dikalkulasi saat checkout.
	// Nilai ini diteruskan dari sesi checkout untuk konsistensi — tidak dihitung ulang di sini.
	ShippingCost      float64 `json:"shipping_cost"`
}

// DigitalReceiptResponse represents the receipt payload
type DigitalReceiptResponse struct {
	OrderNumber     string              `json:"order_number"`
	Items           interface{}         `json:"items"` // simplifies mapping, can use entity.OrderItem
	Voucher         string              `json:"voucher,omitempty"`
	ItemsTotal      float64             `json:"items_total"`
	ShippingCost    float64             `json:"shipping_cost"`
	ShippingService string              `json:"shipping_service"`
	CourierCompany  string              `json:"courier_company"`
	DiscountAmount  float64             `json:"discount_amount"`
	TotalTaxAmount  float64             `json:"total_tax_amount"`
	TaxDetails      []TaxDetailResponse `json:"tax_details,omitempty"`
	TotalAmount     float64             `json:"total_amount"` // GrandTotal
	Currency        string              `json:"currency"`
	PaymentMethod   string              `json:"payment_method"`
	PaymentTime     *string             `json:"payment_time,omitempty"`
	ThankYouMessage string              `json:"thank_you_message"`
	Note            string              `json:"note"`
}

type TaxDetailResponse struct {
	Name   string  `json:"name"`
	Amount float64 `json:"amount"`
}

// OrderTrackingResponse represents the public tracking response
type OrderTrackingResponse struct {
	OrderNumber       string      `json:"order_number"`
	Items             interface{} `json:"items"`
	TotalAmount       float64     `json:"total_amount"`
	CurrentStatus     string      `json:"current_status"`
	StatusDescription string      `json:"status_description"`
	History           interface{} `json:"history"`
	Pipeline          []string    `json:"pipeline"`
	EstimatedDelivery *string     `json:"estimated_delivery_date,omitempty"`
}

// OrderUsecase handles business logic for orders
type OrderUsecase interface {
	CreateOrderFromCart(ctx context.Context, userID int64, req *CreateOrderRequest) (*entity.Order, error)
	GetOrderList(ctx context.Context, userID int64, limit, offset int) ([]entity.Order, int64, error)
	GetOrderDetail(ctx context.Context, userID int64, orderID int64) (*entity.Order, error)
	GetDigitalReceipt(ctx context.Context, userID int64, orderID int64) (*DigitalReceiptResponse, error)
	GetDigitalReceiptUniversal(ctx context.Context, orderRef string, sessionID string) (*DigitalReceiptResponse, error)
	TrackOrder(ctx context.Context, orderNumber, email string) (*OrderTrackingResponse, error)
	// Admin
	GetAllOrders(ctx context.Context, status string, limit, offset int) ([]entity.Order, int64, error)
	UpdateOrderStatus(ctx context.Context, staffID int64, orderID int64, status, waybillID string) error
	BulkUpdateOrderStatus(ctx context.Context, staffID int64, orderIDs []int64, status string) error
	AllocateBiteshipOrder(ctx context.Context, orderID int64) error
	HandleBiteshipWebhook(ctx context.Context, payload map[string]interface{}) error
	GenerateShippingLabel(ctx context.Context, orderID int64) ([]byte, error)
	GenerateBulkShippingLabels(ctx context.Context, orderIDs []int64) ([]byte, error)
	GetDashboardStats(ctx context.Context) (map[string]interface{}, error)
	GetOrderHistory(ctx context.Context, orderID int64) ([]entity.OrderStatusHistory, error)
}
