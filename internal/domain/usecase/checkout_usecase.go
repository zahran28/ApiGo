package usecase

import (
	"context"
	"time"

	"zaza/internal/domain/entity"
	"zaza/internal/pkg/logistics"
)

// ─── Checkout DTOs ──────────────────────────────────────────────────────────

// SubmitAddressRequest is sent by the client in Stage 1.
// Either AddressID (reuse saved address) or inline fields must be provided.
type SubmitAddressRequest struct {
	AddressID int64  `json:"address_id"` // Use existing saved address
	// Inline fields (used if AddressID == 0)
	RecipientName string `json:"recipient_name" validate:"omitempty,required_if=AddressID 0,min=1,max=100"`
	Phone         string `json:"phone" validate:"omitempty,required_if=AddressID 0,min=7,max=20"`
	Email         string `json:"email" validate:"omitempty,required_if=AddressID 0,email"`
	AddressLine   string `json:"address_line" validate:"omitempty,required_if=AddressID 0,min=3"`
	AreaID        string `json:"area_id" validate:"omitempty,required_if=AddressID 0"`
	PostalCode    string `json:"postal_code" validate:"omitempty,min=3,max=12"` // flexible: ID=5 digits, intl varies
	Country       string `json:"country"` // defaults to "ID"
}


// SelectShippingRequest is sent by the client in Stage 2.
type SelectShippingRequest struct {
	CourierCompany string `json:"courier_company"` // e.g. "jne"
	CourierType    string `json:"courier_type"`    // e.g. "reg"
	Price          float64 `json:"price"`
	ServiceName    string `json:"service_name"`
	Duration       string `json:"duration"`
}

// SubmitPaymentRequest is sent by the client in Stage 3.
type SubmitPaymentRequest struct {
	PaymentMethod     string `json:"payment_method" validate:"required,oneof=credit_card qris gopay shopeepay bank_transfer echannel"` // credit_card, qris, gopay, bank_transfer
	CreditCardTokenID string `json:"credit_card_token_id"`                                                                             // from midtrans.js tokenization
	BankTransfer      string `json:"bank_transfer,omitempty"`                                                                          // e.g. "bca", "bni", "bri", "mandiri", "permata"
	VoucherCode       string `json:"voucher_code,omitempty"`                                                                           // Optional voucher code applied in cart
	AffiliateCode     string `json:"affiliate_code,omitempty"`                                                                         // Referral code from ?ref=
}

// ─── Checkout Session (stored in Redis) ─────────────────────────────────────

// CheckoutSessionAddress holds address data in the session.
type CheckoutSessionAddress struct {
	AddressID     int64  `json:"address_id"`
	RecipientName string `json:"recipient_name"`
	Phone         string `json:"phone"`
	Email         string `json:"email"`
	AddressLine   string `json:"address_line"`
	AreaID        string `json:"area_id"`
	Province      string `json:"province"`
	City          string `json:"city"`
	PostalCode    string `json:"postal_code"`
	Country       string `json:"country"`
}

// CheckoutSessionShipping holds selected courier info.
type CheckoutSessionShipping struct {
	CourierCompany string  `json:"courier_company"`
	CourierType    string  `json:"courier_type"`
	ServiceName    string  `json:"service_name"`
	Price          float64 `json:"price"`
	Duration       string  `json:"duration"`
}

// CheckoutSession is the full session stored in Redis.
type CheckoutSession struct {
	SessionID      string                   `json:"session_id"`
	UserID         int64                    `json:"user_id,omitempty"` // populated if user is logged in
	Step           int                      `json:"step"` // 1=address, 2=shipping, 3=payment
	Address        *CheckoutSessionAddress  `json:"address,omitempty"`
	Shipping       *CheckoutSessionShipping `json:"shipping,omitempty"`
	IdempotencyKey string                   `json:"idempotency_key"`
	CreatedAt      time.Time                `json:"created_at"`
}

// ─── Payment Result ─────────────────────────────────────────────────────────

// PaymentResult is returned after Stage 3 is completed.
type PaymentResult struct {
	OrderID      int64  `json:"order_id"`
	OrderNumber  string `json:"order_number"` // UUID-based for public polling
	Status       string `json:"status"`
	PaymentURL   string `json:"payment_url,omitempty"`   // 3DS redirect or deeplink
	QRISImageURL string `json:"qris_image_url,omitempty"` // QRIS image URL
}

// ─── Stock Validation ───────────────────────────────────────────────────────

type StockValidationItem struct {
	ProductID    string `json:"product_id"`
	ProductName  string `json:"product_name"`
	Size         string `json:"size,omitempty"`
	Requested    int    `json:"requested"`
	Available    int    `json:"available"`
	IsSufficient bool   `json:"is_sufficient"`
}

type StockValidationResponse struct {
	Valid bool                  `json:"valid"`
	Items []StockValidationItem `json:"items"`
}

// ─── Checkout Usecase Interface ─────────────────────────────────────────────

// CheckoutUsecase defines the contract for the 3-stage checkout flow.
type CheckoutUsecase interface {
	// Stage 1: Submit/select address, snapshot cart, create Redis session
	SubmitAddress(ctx context.Context, sessionID string, req SubmitAddressRequest) (*CheckoutSession, error)
	// Stage 2: Fetch rates from Biteship, return them. Then accept selected courier.
	GetShippingRates(ctx context.Context, sessionID string) ([]logistics.RateResponse, error)
	SelectShipping(ctx context.Context, sessionID string, req SelectShippingRequest) (*CheckoutSession, error)
	// Stage 3: Process payment → create order → charge Midtrans → clear cart
	SubmitPayment(ctx context.Context, sessionID string, req SubmitPaymentRequest) (*PaymentResult, error)

	// GetSession returns the current checkout session for a user (for frontend state recovery).
	GetSession(ctx context.Context, sessionID string) (*CheckoutSession, error)
	// DeleteSession removes the checkout session, effectively explicitly unlocking the cart.
	DeleteSession(ctx context.Context, sessionID string) error
	// GetOrderStatus returns the payment status of an order by ID (guest-accessible).
	GetOrderStatus(ctx context.Context, orderNumber string, sessionID string) (string, error)

	// ValidateStock checks real-time availability of items in the checkout session.
	ValidateStock(ctx context.Context, sessionID string) (*StockValidationResponse, error)
}

// ─── Webhook Trigger ────────────────────────────────────────────────────────

// ShipmentCreationResult is the result of auto-creating a shipment via webhook.
type ShipmentCreationResult struct {
	BiteshipOrderID string `json:"biteship_order_id"`
	TrackingID      string `json:"tracking_id"`
	WaybillID       string `json:"waybill_id"`
}

// OrderWithAddress is a helper to pass full order + address for shipment creation.
type OrderWithAddress struct {
	Order   *entity.Order
	Address *entity.Address
}
