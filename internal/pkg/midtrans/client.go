package midtrans

import (
	"context"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	mid "github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/coreapi"
	"zaza/internal/pkg/resilience"
)

type clientImpl struct {
	coreClient coreapi.Client
	serverKey  string
	isProduction bool
	cb         resilience.CircuitBreakerWrapper
}

// NewClient creates a new instance of the PaymentGateway wrapper.
// It initializes the underlying midtrans coreapi HTTP client.
// Based on the Clean Code standard, this implementation is hidden behind the PaymentGateway interface.
func NewClient(serverKey string, isProduction bool, cb resilience.CircuitBreakerWrapper) PaymentGateway {
	var c coreapi.Client

	env := mid.Sandbox
	if isProduction {
		env = mid.Production
	}

	c.New(serverKey, env)

	return &clientImpl{
		coreClient:   c,
		serverKey:    serverKey,
		isProduction: isProduction,
		cb:           cb,
	}
}

// CreateCharge maps our Domain/DTO request to Midtrans' specific Core API ChargeReq
func (c *clientImpl) CreateCharge(ctx context.Context, req *ChargeRequest) (*coreapi.ChargeResponse, error) {
	midReq := &coreapi.ChargeReq{
		PaymentType: coreapi.CoreapiPaymentType(req.PaymentType),
		TransactionDetails: mid.TransactionDetails{
			OrderID:  req.OrderID,
			GrossAmt: req.GrossAmount,
		},
	}

	// CustomerDetails is MANDATORY in Production for fraud detection.
	// Midtrans may silently reject or hold transactions without it.
	if req.CustomerDetail != nil {
		midReq.CustomerDetails = &mid.CustomerDetails{
			FName: req.CustomerDetail.FName,
			LName: req.CustomerDetail.LName,
			Email: req.CustomerDetail.Email,
			Phone: req.CustomerDetail.Phone,
		}
	}

	if req.ExpiryDuration > 0 {
		midReq.CustomExpiry = &coreapi.CustomExpiry{
			ExpiryDuration: req.ExpiryDuration,
			Unit:           req.ExpiryUnit,
		}
	}

	if len(req.ItemDetails) > 0 {
		var midItems []mid.ItemDetails
		for _, item := range req.ItemDetails {
			midItems = append(midItems, mid.ItemDetails{
				ID:    item.ID,
				Price: item.Price,
				Qty:   item.Qty,
				Name:  item.Name,
			})
		}
		midReq.Items = &midItems
	}

	// Handle specific payment types as required by Midtrans Core API
	switch req.PaymentType {
	case "gopay":
		midReq.PaymentType = coreapi.PaymentTypeGopay
		// In production, GoPay requires a callback URL for deep-link redirect
		midReq.Gopay = &coreapi.GopayDetails{
			EnableCallback: true,
		}
	case "qris":
		midReq.PaymentType = coreapi.PaymentTypeQris
		// Omit explicit Acquirer in Sandbox to prevent "error=116 merchant not found"
		// Midtrans will auto-select the standard QRIS acquirer enabled for your account.
	case "credit_card":
		midReq.PaymentType = coreapi.PaymentTypeCreditCard
		midReq.CreditCard = &coreapi.CreditCardDetails{
			TokenID:        req.CreditCardTokenID,
			Authentication: true,
			// Bank acquirer — Production requires this to be set.
			// "bni" is the most commonly enabled acquirer; leave empty for auto.
			Bank: req.Bank,
		}
	case "bank_transfer", "echannel":
		// Handled below with BankTransfer details
		if req.BankTransfer != "" {
			lowerBank := strings.ToLower(req.BankTransfer)
			switch lowerBank {
			case "bca":
				midReq.PaymentType = coreapi.PaymentTypeBankTransfer
				midReq.BankTransfer = &coreapi.BankTransferDetails{
					Bank: mid.BankBca,
				}
			case "bni":
				midReq.PaymentType = coreapi.PaymentTypeBankTransfer
				midReq.BankTransfer = &coreapi.BankTransferDetails{
					Bank: mid.BankBni,
				}
			case "bri":
				midReq.PaymentType = coreapi.PaymentTypeBankTransfer
				midReq.BankTransfer = &coreapi.BankTransferDetails{
					Bank: mid.BankBri,
				}
			case "permata":
				midReq.PaymentType = coreapi.PaymentTypeBankTransfer
				midReq.BankTransfer = &coreapi.BankTransferDetails{
					Bank: mid.BankPermata,
				}
			case "mandiri":
				// Mandiri uses E-Channel, not standard bank transfer
				midReq.PaymentType = coreapi.PaymentTypeEChannel
				midReq.EChannel = &coreapi.EChannelDetail{
					BillInfo1: "Payment for order " + req.OrderID,
					BillInfo2: "ZAZA E-Commerce",
				}
			}
		}
	}

	// Debug: log the exact payload being sent to Midtrans
	payloadJSON, _ := json.Marshal(midReq)
	slog.Info("[Midtrans] Charge request payload",
		"env", func() string {
			if c.isProduction {
				return "production"
			}
			return "sandbox"
		}(),
		"gross_amount", midReq.TransactionDetails.GrossAmt,
		"order_id", midReq.TransactionDetails.OrderID,
		"payment_type", midReq.PaymentType,
		"has_customer", midReq.CustomerDetails != nil,
		"payload", string(payloadJSON))

	execRes, err := c.cb.Execute(func() (interface{}, error) {
		res, midErr := c.coreClient.ChargeTransaction(midReq)
		
		// Bulletproof check: If Midtrans returns 200/201, it is 100% successful
		// Bypass any SDK typed-nil bug or false-positive error wrapping
		if res != nil && (res.StatusCode == "200" || res.StatusCode == "201") {
			return res, nil
		}
		
		if midErr != nil {
			return res, midErr
		}
		return res, nil
	})

	if err != nil {
		res, _ := execRes.(*coreapi.ChargeResponse)
		// Extract meaningful error details from Midtrans response
		midtransErr := extractMidtransError(err, res)
		slog.Error("[Midtrans] Charge failed",
			"order_id", req.OrderID,
			"payment_type", req.PaymentType,
			"error", midtransErr,
		)
		return nil, fmt.Errorf("midtrans API error: %s", midtransErr)
	}

	res := execRes.(*coreapi.ChargeResponse)

	// Log response for diagnostics
	slog.Info("[Midtrans] Charge successful",
		"order_id", req.OrderID,
		"transaction_status", res.TransactionStatus,
		"fraud_status", res.FraudStatus,
		"payment_type", res.PaymentType,
		"actions_count", len(res.Actions),
	)

	return res, nil
}

// extractMidtransError tries to pull a meaningful error message from the
// Midtrans SDK error and/or partial response. This helps diagnose
// "402 Payment channel not activated" vs "401 Unauthorized" etc.
func extractMidtransError(err error, res *coreapi.ChargeResponse) string {
	if res != nil && res.StatusCode != "" {
		return fmt.Sprintf("[%s] %s", res.StatusCode, res.StatusMessage)
	}
	return err.Error()
}

// VerifySignature validates the SHA512 signature sent in Midtrans webhook payloads
func (c *clientImpl) VerifySignature(orderIDStr, statusCode, grossAmountStr, signatureKey string) error {
	// SHA512(order_id + status_code + gross_amount + ServerKey)
	hashData := orderIDStr + statusCode + grossAmountStr + c.serverKey
	hash := sha512.New()
	hash.Write([]byte(hashData))
	expectedSignature := hex.EncodeToString(hash.Sum(nil))

	if signatureKey != expectedSignature {
		return fmt.Errorf("invalid signature key: expected %s, got %s", expectedSignature, signatureKey)
	}

	return nil
}

// RefundTransaction initiates a refund via Midtrans Core API.
// In sandbox mode, Midtrans often rejects refunds for expired or QRIS transactions,
// so we simulate a successful refund to allow end-to-end testing.
func (c *clientImpl) RefundTransaction(ctx context.Context, orderID string, amount int64, reason string) (*coreapi.RefundResponse, error) {
	refundKey := fmt.Sprintf("%s-refund-%d", orderID, time.Now().UnixNano())

	// Sandbox bypass: simulate successful refund for development/testing
	if !c.isProduction {
		slog.Info("[Midtrans] Sandbox mode — simulating refund success",
			"orderID", orderID, "amount", amount, "refundKey", refundKey)
		return &coreapi.RefundResponse{
			RefundKey: refundKey,
		}, nil
	}

	req := &coreapi.RefundReq{
		Reason:    reason,
		RefundKey: refundKey,
	}

	if amount > 0 {
		req.Amount = amount
	}

	execRes, err := c.cb.Execute(func() (interface{}, error) {
		return c.coreClient.RefundTransaction(orderID, req)
	})

	if err != nil {
		return nil, fmt.Errorf("midtrans API refund error: %w", err)
	}

	res := execRes.(*coreapi.RefundResponse)
	return res, nil
}
