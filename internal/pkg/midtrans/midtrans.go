package midtrans

import (
	"context"

	"github.com/midtrans/midtrans-go/coreapi"
)

// PaymentGateway defines the contract for our Midtrans integration
type PaymentGateway interface {
	// CreateCharge initiates a payment transaction
	CreateCharge(ctx context.Context, req *ChargeRequest) (*coreapi.ChargeResponse, error)
	// VerifySignature validates incoming webhook payloads
	VerifySignature(orderIDStr, statusCode, grossAmountStr, signatureKey string) error
	// RefundTransaction initiates a refund via Midtrans API
	RefundTransaction(ctx context.Context, orderID string, amount int64, reason string) (*coreapi.RefundResponse, error)
}

// ChargeRequest is the DTO for initiating a midtrans charge
type ChargeRequest struct {
	OrderID            string
	GrossAmount        int64
	PaymentType        string
	BankTransfer       string // e.g., "bca", "bni", "mandiri"
	CreditCardTokenID  string // for debit/credit card
	Bank               string // acquirer bank for credit card, e.g. "bni", "bca" (Production)
	RedirectURL        string // URL to return to after payment/3DS
	CustomerDetail     *CustomerDetail
	ItemDetails        []ItemDetail
	ExpiryDuration     int    // e.g. 30
	ExpiryUnit         string // e.g. "minute"
}

// CustomerDetail is the DTO for customer info sent to Midtrans
type CustomerDetail struct {
	FName string
	LName string
	Email string
	Phone string
}

// ItemDetail is the DTO for order item details sent to Midtrans
type ItemDetail struct {
	ID    string
	Price int64
	Qty   int32
	Name  string
}
