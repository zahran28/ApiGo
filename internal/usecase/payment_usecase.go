package usecase

import (
	"context"
	"fmt"
	"time"

	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	"zaza/internal/domain/usecase"
	"zaza/internal/pkg/mailer"
	"zaza/internal/pkg/midtrans"
	"zaza/internal/pkg/pdf"
	"log/slog"

	"github.com/redis/go-redis/v9"
)

type paymentUsecase struct {
	orderRepo   repository.OrderRepository
	productRepo repository.ProductRepository
	mailer      mailer.EmailSender
	gateway     midtrans.PaymentGateway
	orderUC     usecase.OrderUsecase
	checkoutUC  usecase.CheckoutUsecase
	cartRepo    repository.CartRepository
	rdb         *redis.Client
	frontendURL string
}

func NewPaymentUsecase(orderRepo repository.OrderRepository, productRepo repository.ProductRepository, cartRepo repository.CartRepository, rdb *redis.Client, emailer mailer.EmailSender, gateway midtrans.PaymentGateway, checkoutUC usecase.CheckoutUsecase, frontendURL string) usecase.PaymentUsecase {
	return &paymentUsecase{
		orderRepo:   orderRepo,
		productRepo: productRepo,
		cartRepo:    cartRepo,
		rdb:         rdb,
		mailer:      emailer,
		gateway:     gateway,
		checkoutUC:  checkoutUC,
		frontendURL: frontendURL,
	}
}

// SetCheckoutUsecase wires the checkout usecase into payment after both are initialized.
// Necessary to break circular dependency between the two usecases.
func SetCheckoutUsecase(pu usecase.PaymentUsecase, cu usecase.CheckoutUsecase) {
	if p, ok := pu.(*paymentUsecase); ok {
		p.checkoutUC = cu
	}
}

// SetOrderUsecase wires the order usecase into payment to allow auto-allocation.
func SetOrderUsecase(pu usecase.PaymentUsecase, ou usecase.OrderUsecase) {
	if p, ok := pu.(*paymentUsecase); ok {
		p.orderUC = ou
	}
}


func (u *paymentUsecase) CreateCharge(ctx context.Context, order *entity.Order, ccTokenID string) error {
	orderIDStr := order.OrderNumber

	req := &midtrans.ChargeRequest{
		OrderID:           orderIDStr,
		GrossAmount:       int64(order.GrandTotal),
		PaymentType:       order.PaymentMethod,
		CreditCardTokenID: ccTokenID,
		RedirectURL:       u.frontendURL + "/checkout", // 🔑 Dynamic 3DS return URL
		ExpiryDuration:     10,
		ExpiryUnit:         "minute",
	}

	// Midtrans requires specific parameters based on the payment type
	// Note: Only non-bank transfer types are supported (card, qris, gopay)

	// Map Order Items to Midtrans ItemDetails
	if len(order.Items) > 0 {
		var itemDetails []midtrans.ItemDetail
		for _, item := range order.Items {
			itemDetails = append(itemDetails, midtrans.ItemDetail{
				ID:    item.ProductID,
				Price: int64(item.ProductPrice),
				Qty:   int32(item.Quantity),
				Name:  item.ProductName,
			})
		}
		// Add shipping cost as an item detail if it exists
		if order.ShippingCost > 0 {
			itemDetails = append(itemDetails, midtrans.ItemDetail{
				ID:    "SHIPPING_FEE",
				Price: int64(order.ShippingCost),
				Qty:   1,
				Name:  "Shipping Fee",
			})
		}
		req.ItemDetails = itemDetails
	}

	res, err := u.gateway.CreateCharge(ctx, req)
	if err != nil {
		return fmt.Errorf("failed to create midtrans charge: %w", err)
	}

	midtransURL := res.RedirectURL
	if req.PaymentType == "qris" && len(res.Actions) > 0 {
		for _, action := range res.Actions {
			if action.Name == "generate-qr-code" {
				midtransURL = action.URL
				break
			}
		}
	}

	// Update order with Midtrans details
	updateParam := repository.UpdateOrderStatusParam{
		Status:              order.Status, // Keep existing status, usually PENDING
		MidtransPaymentType: res.PaymentType,
		MidtransURL:         midtransURL,
	}

	if err := u.orderRepo.UpdateStatus(ctx, order.ID, updateParam); err != nil {
		return fmt.Errorf("failed to save midtrans details to order: %w", err)
	}

	// Make sure order instance is updated as well for the caller
	order.MidtransPaymentType = res.PaymentType
	order.MidtransURL = midtransURL

	return nil
}

func (u *paymentUsecase) HandleWebhook(ctx context.Context, payload map[string]interface{}) error {
	orderIDStr, ok := payload["order_id"].(string)
	if !ok {
		return fmt.Errorf("missing order_id in webhook payload")
	}

	statusCode, _ := payload["status_code"].(string)
	grossAmountStr, _ := payload["gross_amount"].(string)
	signatureKey, _ := payload["signature_key"].(string)
	transactionStatus, _ := payload["transaction_status"].(string)

	// 1. Verify Signature Key using Gateway
	if err := u.gateway.VerifySignature(orderIDStr, statusCode, grossAmountStr, signatureKey); err != nil {
		return fmt.Errorf("invalid signature key: %w", err)
	}

	// 2. We use orderNumber format from Midtrans, so no need to parse to int
	orderNumberStr := orderIDStr
	if orderNumberStr == "" {
		return fmt.Errorf("invalid order_id format from webhook")
	}

	transactionID, ok := payload["transaction_id"].(string)
	if ok && transactionID != "" {
		// Idempotency: Jika webhook event ini sudah diproses untuk transactionId dan transactionStatus tersebut, skip.
		idemKey := fmt.Sprintf("idempotency:midtrans_webhook:%s:%s", transactionID, transactionStatus)
		locked, err := u.rdb.SetNX(ctx, idemKey, "1", 24*time.Hour).Result()
		if err == nil && !locked {
			slog.Info("Webhook Idempotency: event already processed, skipping", "transaction_id", transactionID, "status", transactionStatus)
			return nil
		}
	}
	
	slog.Info("[WEBHOOK] Processing notification", "order_number", orderNumberStr, "status", transactionStatus)

	// 3. Determine new order status based on Midtrans transactionStatus
	newStatus := entity.OrderStatusPending

	switch transactionStatus {
	case "capture", "settlement":
		newStatus = entity.OrderStatusOrder
	case "deny", "cancel", "expire":
		newStatus = entity.OrderStatusCanceled
	case "pending":
		newStatus = entity.OrderStatusPending
	default:
		return fmt.Errorf("unknown transaction status: %s", transactionStatus)
	}

	// 4. Update the order in the database within a transaction, handling stock deduction & history
	err := u.orderRepo.WithTx(ctx, func(txRepo repository.OrderRepository) error {
		tx := txRepo.GetDB()

		var order entity.Order
		if err := tx.WithContext(ctx).Preload("Items").Preload("Address").Where("order_number = ?", orderNumberStr).First(&order).Error; err != nil {
			return err
		}

		// Enterprise #6: State Machine Guard
		// Do not process regression if order is already far into the pipeline or finalized.
		if order.Status == entity.OrderStatusPacking || 
		   order.Status == entity.OrderStatusDelivery || 
		   order.Status == entity.OrderStatusDone {
			slog.Warn("State Machine Guard: ignoring late webhook for advanced order", "current", order.Status, "webhook_new", newStatus)
			return nil // Return gracefully to ACK midtrans webhook
		}

		if order.Status == entity.OrderStatusCanceled && newStatus != entity.OrderStatusCanceled {
			slog.Warn("State Machine Guard: ignoring capture for already canceled order", "webhook_new", newStatus)
			return nil
		}

		if order.Status == entity.OrderStatusOrder && newStatus == entity.OrderStatusOrder {
			slog.Debug("State Machine Guard: order already marked as ORDER/Paid", "status", newStatus)
			return nil
		}

		// Fetch user's email as fallback in case address email is empty
		var userEmail string
		_ = tx.WithContext(ctx).Raw("SELECT email FROM users WHERE id = ?", order.UserID).Scan(&userEmail).Error

		// 4a. IF PAYMENT FAILED (Expired/Canceled/Denied): Restore Stock + Unlock Cart
		if newStatus == entity.OrderStatusCanceled {
			for _, item := range order.Items {
				prod, err := u.productRepo.GetByIDForUpdate(ctx, tx, item.ProductID)
				if err != nil {
					return err
				}

				// Restore stock: Deduct negative quantity
				if err := prod.DeductStock(item.Size, -item.Quantity); err != nil {
					return err
				}

				// Re-activate if was hidden
				if prod.Stock > 0 {
					prod.IsActive = true
				}

				if err := tx.Save(prod).Error; err != nil {
					return err
				}
			}

			// Unlock the cart by deleting the checkout session
			// Use the stored CartSessionID (works for both User and Guest)
			if u.checkoutUC != nil && order.CartSessionID != "" {
				if err := u.checkoutUC.DeleteSession(ctx, order.CartSessionID); err != nil {
					slog.Warn("failed to delete checkout session on cancel", "order", order.OrderNumber)
				}
			}
		} else if newStatus == entity.OrderStatusOrder {
			// 4b. IF PAYMENT SUCCESS: Stock was already reserved in SubmitPayment stage.
			// Just record history and move to ORDER status.
			history := &entity.OrderStatusHistory{
				OrderID:     order.ID,
				Status:      entity.OrderStatusOrder,
				Description: "Payment confirmed, order is being prepared",
			}
			if err := txRepo.CreateHistory(ctx, history); err != nil {
				return err
			}

			// 4c. IF PAYMENT SUCCESS: Clear the specific cart
			if order.CartSessionID != "" {
				if err := u.cartRepo.Clear(ctx, order.CartSessionID); err != nil {
					slog.Warn("failed to clear cart on payment success", "order", order.OrderNumber)
					// We don't fail the whole transaction if cart clearing fails
				}
			}

			// Send Async Email (HIGH-18: Use background context)
			if u.mailer != nil {
				go func(orderToEmail entity.Order, fallbackEmail string) {
					defer func() {
						if r := recover(); r != nil {
							slog.Error("PANIC in email worker goroutine", "order_number", orderToEmail.OrderNumber, "error", r)
						}
					}()

					// Don't capture parent ctx - use Background
					bgCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
					defer cancel()

					var pdfBytes []byte
					if pdfData, err := pdf.GenerateInvoice(&orderToEmail); err == nil {
						pdfBytes = pdfData
					}

					// Determine target email
					toEmail := ""
					if orderToEmail.Address != nil && orderToEmail.Address.Email != "" {
						toEmail = orderToEmail.Address.Email
					} else {
						toEmail = fallbackEmail
					}

					if toEmail != "" {
						trackingURL := fmt.Sprintf("%s/track/%s?email=%s", u.frontendURL, orderToEmail.OrderNumber, toEmail)
						
						// Pass bgCtx to the mailer interface 
						err := u.mailer.SendOrderConfirmation(bgCtx, toEmail, &orderToEmail, trackingURL, pdfBytes)
						if err != nil {
							slog.Error("Failed to send order confirmation email", "order_number", orderToEmail.OrderNumber, "error", err)
						} else {
							slog.Info("[WEBHOOK] Successfully sent order confirmation email", "order", orderToEmail.OrderNumber, "target", toEmail)
						}
					} else {
						slog.Error("Failed to send email: no valid address found", "order_number", orderToEmail.OrderNumber)
					}
				}(order, userEmail)
			}
			// Auto Allocate Biteship
			if u.orderUC != nil {
				go func(orderID int64) {
					defer func() {
						if r := recover(); r != nil {
							slog.Error("PANIC in auto-allocate goroutine", "order_id", orderID, "error", r)
						}
					}()

					bgCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
					defer cancel()

					err := u.orderUC.AllocateBiteshipOrder(bgCtx, orderID)
					if err != nil {
						slog.Error("Failed to auto-allocate BiteshipOrder", "order_id", orderID, "error", err)
					} else {
						slog.Info("Successfully auto-allocated BiteshipOrder on Payment Success", "order_id", orderID)
					}
				}(order.ID)
			}
		} else if order.Status != newStatus {
			// 4c. Other status changes
			history := &entity.OrderStatusHistory{
				OrderID:     order.ID,
				Status:      newStatus,
				Description: fmt.Sprintf("Order status changed to %s", newStatus),
			}
			_ = txRepo.CreateHistory(ctx, history)
		}

		updateParam := repository.UpdateOrderStatusParam{
			Status: newStatus,
		}
		if err := txRepo.UpdateStatus(ctx, order.ID, updateParam); err != nil {
			return err
		}
		
		if newStatus == entity.OrderStatusOrder {
			slog.Info("[WEBHOOK] Order successfully marked as PAID", "order", order.OrderNumber)
		}
		return nil
	})

	return err
}

func (u *paymentUsecase) RefundOrder(ctx context.Context, orderID int64, reason string) error {
	order, err := u.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return err
	}

	if order.Status != entity.OrderStatusOrder && order.Status != entity.OrderStatusPacking && order.Status != entity.OrderStatusDelivery {
		return fmt.Errorf("order cannot be refunded in current status: %s", order.Status)
	}

	err = u.orderRepo.WithTx(ctx, func(txRepo repository.OrderRepository) error {
		tx := txRepo.GetDB()

		if err := tx.WithContext(ctx).Preload("Items").Where("id = ?", order.ID).First(&order).Error; err != nil {
			return err
		}

		// Re-check status within lock
		if order.Status != entity.OrderStatusOrder && order.Status != entity.OrderStatusPacking && order.Status != entity.OrderStatusDelivery {
			return fmt.Errorf("order cannot be refunded in current status: %s", order.Status)
		}

		// HIGH-V2-07: Call Midtrans AFTER acquiring DB lock
		_, err := u.gateway.RefundTransaction(ctx, order.OrderNumber, int64(order.GrandTotal), reason)
		if err != nil {
			return fmt.Errorf("failed to initiate refund: %w", err)
		}

		for _, item := range order.Items {
			prod, err := u.productRepo.GetByIDForUpdate(ctx, tx, item.ProductID)
			if err != nil {
				return err
			}

			if err := prod.DeductStock(item.Size, -item.Quantity); err != nil {
				return err
			}

			if prod.Stock > 0 {
				prod.IsActive = true
			}

			if err := tx.Save(prod).Error; err != nil {
				return err
			}
		}

		history := &entity.OrderStatusHistory{
			OrderID:     order.ID,
			Status:      entity.OrderStatusCanceled,
			Description: fmt.Sprintf("Refund processed: %s", reason),
		}
		if err := txRepo.CreateHistory(ctx, history); err != nil {
			return err
		}

		updateParam := repository.UpdateOrderStatusParam{
			Status: entity.OrderStatusCanceled,
		}
		return txRepo.UpdateStatus(ctx, order.ID, updateParam)
	})

	return err
}
