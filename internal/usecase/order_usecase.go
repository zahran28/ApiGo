package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	"zaza/internal/domain/usecase"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/logistics"
	"zaza/internal/pkg/mailer"
	"zaza/internal/pkg/pdf"
	"zaza/internal/pkg/util"
	"github.com/redis/go-redis/v9"
)

// MED-03: Package-level valid transitions map — avoids allocation on every call.
var validTransitions = map[string][]string{
	"PENDING":          {"ORDER", "CANCELLED"},
	"ORDER":            {"PAID", "PACKING", "CANCELLED", "PICKING"},
	"PAID":             {"PACKING", "CANCELLED", "PICKING"},
	"PICKING":          {"PACKING", "READY_TO_PACK", "CANCELLED"},
	"PACKING":          {"READY_FOR_PICKUP", "DELIVERY", "CANCELLED"},
	"READY_TO_PACK":    {"READY_FOR_PICKUP", "PACKING", "DELIVERY", "CANCELLED"},
	"READY_FOR_PICKUP": {"DELIVERY", "IN_DELIVERY", "CANCELLED"},
	"IN_DELIVERY":      {"DELIVERY", "DONE"},
	"DELIVERY":         {"DONE"},
}

type orderUsecase struct {
	orderRepo   repository.OrderRepository
	addressRepo repository.AddressRepository
	cartRepo    repository.CartRepository
	productRepo repository.ProductRepository
	paymentUC   usecase.PaymentUsecase
	logisticsGW logistics.Gateway
	notifUC     usecase.NotificationUsecase
	authRepo    repository.AuthRepository
	reviewRepo  repository.ReviewRepository
	rdb          *redis.Client
	mailer       mailer.EmailSender
	settingsRepo repository.StoreSettingsRepository
	affiliateUC  usecase.AffiliateUsecase
	frontendURL  string
}

func NewOrderUsecase(
	orderRepo repository.OrderRepository,
	addressRepo repository.AddressRepository,
	cartRepo repository.CartRepository,
	productRepo repository.ProductRepository,
	paymentUC usecase.PaymentUsecase,
	logisticsGW logistics.Gateway,
	notifUC usecase.NotificationUsecase,
	authRepo repository.AuthRepository,
	reviewRepo repository.ReviewRepository,
	rdb *redis.Client,
	mailer mailer.EmailSender,
	settingsRepo repository.StoreSettingsRepository,
	affiliateUC usecase.AffiliateUsecase,
	frontendURL string,
) usecase.OrderUsecase {
	return &orderUsecase{
		orderRepo:    orderRepo,
		addressRepo:  addressRepo,
		cartRepo:     cartRepo,
		productRepo:  productRepo,
		paymentUC:    paymentUC,
		logisticsGW:  logisticsGW,
		notifUC:      notifUC,
		authRepo:     authRepo,
		reviewRepo:   reviewRepo,
		rdb:          rdb,
		mailer:       mailer,
		settingsRepo: settingsRepo,
		affiliateUC:  affiliateUC,
		frontendURL:  frontendURL,
	}
}

func (u *orderUsecase) CreateOrderFromCart(ctx context.Context, userID int64, req *usecase.CreateOrderRequest) (*entity.Order, error) {
	// 1. Validate Address
	addr, err := u.addressRepo.FindByID(ctx, req.AddressID)
	if err != nil {
		return nil, err
	}
	if addr == nil || addr.UserID != userID {
		return nil, apperror.New(http.StatusBadRequest, "BAD_REQUEST", "invalid address selected")
	}

	// 2. Fetch User Cart
	userIDStr := strconv.FormatInt(userID, 10)
	cartItems, err := u.cartRepo.GetItems(ctx, userIDStr)
	if err != nil {
		return nil, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch cart", err)
	}
	if len(cartItems) == 0 {
		return nil, apperror.New(http.StatusBadRequest, "BAD_REQUEST", "cart is empty")
	}

	// 3. Prepare Order & Calculate Totals
	order := &entity.Order{
		UserID:          userID,
		AddressID:       req.AddressID,
		Status:          entity.OrderStatusPending,
		ShippingService: req.ShippingService,
		PaymentMethod:   req.PaymentMethod,
		// Gunakan biaya pengiriman dari request (dikalkulasi saat checkout).
		// Fallback ke 0 jika tidak dikirim oleh client.
		ShippingCost: req.ShippingCost,
	}

	// CRIT-V2-02: Batch fetch all products to eliminate N+1 queries
	cleanIDs := make([]string, len(cartItems))
	for i, ci := range cartItems {
		cleanIDs[i] = strings.Split(ci.ProductID, ":")[0]
	}
	products, err := u.productRepo.GetByIDs(ctx, cleanIDs)
	if err != nil {
		return nil, apperror.Wrap(http.StatusInternalServerError, "DATABASE_ERROR", "failed to batch fetch products", err)
	}
	productMap := make(map[string]*entity.Product)
	for i := range products {
		productMap[products[i].ID.String()] = &products[i]
	}

	var orderItems []entity.OrderItem
	var totalAmount float64
	// CRIT-05: Track the cart index for each order item to avoid index mismatch
	// when cart items are skipped (product not found).
	var cartIndexes []int

	for ci, cItem := range cartItems {
		cleanID := strings.Split(cItem.ProductID, ":")[0]

		prod, ok := productMap[cleanID]
		if !ok || prod == nil {
			return nil, apperror.New(http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("product not found: %s", cleanID))
		}

		if prod.Stock < cItem.Quantity {
			return nil, apperror.ErrInsufficientStock
		}

		subtotal := float64(cItem.Quantity) * prod.Price

		productName := prod.Name
		if cItem.Size != "" {
			productName = fmt.Sprintf("%s (Size: %s)", prod.Name, cItem.Size)
		}

		orderItems = append(orderItems, entity.OrderItem{
			ProductID:    prod.ID.String(),
			ProductName:  productName,
			ProductPrice: prod.Price,
			Quantity:     cItem.Quantity,
			Subtotal:     subtotal,
		})
		cartIndexes = append(cartIndexes, ci)

		totalAmount += subtotal
	}

	order.Items = orderItems
	order.TotalAmount = totalAmount
	order.GrandTotal = totalAmount + order.ShippingCost

	// 4. Execute Transaction (stock deduction + order creation)
	err = u.orderRepo.WithTx(ctx, func(txRepo repository.OrderRepository) error {
		// a. Create Order & Order Items
		if err := txRepo.Create(ctx, order); err != nil {
			return err
		}

		// b. Update Product Stock (Atomic Deduction with Locking)
		tx := txRepo.GetDB()
		for i, item := range order.Items {
			cleanID := strings.Split(item.ProductID, ":")[0]

			// Lock product row (SELECT FOR UPDATE)
			prod, err := u.productRepo.GetByIDForUpdate(ctx, tx, cleanID)
			if err != nil {
				return err
			}

			// CRIT-05: Use tracked cart index instead of order item index
			// to prevent mismatch when cart items were skipped.
			size := cartItems[cartIndexes[i]].Size

			if err := prod.DeductStock(size, item.Quantity); err != nil {
				return apperror.New(http.StatusUnprocessableEntity, "INSUFFICIENT_STOCK", err.Error())
			}

			if err := tx.Save(prod).Error; err != nil {
				return err
			}
		}

		// CRIT-V2-02: Do NOT clear cart here — cart is cleared only when payment
		// succeeds (via webhook in payment_usecase.go:257). This prevents data loss
		// if Midtrans charge fails below.

		return nil
	})

	if err != nil {
		return nil, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to create order", err)
	}

	// 🚩 TRIGGER ORDER RECEIVED EMAIL (NEW)
	if u.mailer != nil {
		go func(o entity.Order) {
			defer func() {
				if r := recover(); r != nil {
					slog.Error("PANIC in order received email worker", "error", r)
				}
			}()

			// Fetch full address for email rendering
			bgCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()

			fullOrder, err := u.orderRepo.FindByID(bgCtx, o.ID)
			if err != nil || fullOrder == nil {
				return
			}

			toEmail := ""
			if fullOrder.Address != nil && fullOrder.Address.Email != "" {
				toEmail = fullOrder.Address.Email
			}

			if toEmail != "" {
				trackingURL := fmt.Sprintf("%s/track/%s?email=%s", u.frontendURL, fullOrder.OrderNumber, toEmail)
				err := u.mailer.SendOrderReceived(bgCtx, toEmail, fullOrder, trackingURL)
				if err != nil {
					slog.Error("Failed to send order received email", "order", fullOrder.OrderNumber, "error", err)
				} else {
					slog.Info("Successfully sent order received email", "order", fullOrder.OrderNumber)
				}
			}
		}(*order)
	}

	// 5. Trigger Midtrans Core API request
	if err := u.paymentUC.CreateCharge(ctx, order, req.CreditCardTokenID); err != nil {
		// CRIT-V2-02: Midtrans failed AFTER stock deducted — run compensating transaction
		// to restore stock and cancel the order so the user can retry.
		slog.Error("Midtrans charge failed, reversing stock deduction",
			"order_id", order.ID, "order_number", order.OrderNumber, "error", err)

		reverseErr := u.orderRepo.WithTx(ctx, func(txRepo repository.OrderRepository) error {
			tx := txRepo.GetDB()
			for i, item := range order.Items {
				cleanID := strings.Split(item.ProductID, ":")[0]
				prod, lockErr := u.productRepo.GetByIDForUpdate(ctx, tx, cleanID)
				if lockErr != nil {
					return lockErr
				}
				// Restore stock (negative deduction) — use tracked cart index
				_ = prod.DeductStock(cartItems[cartIndexes[i]].Size, -item.Quantity)
				if prod.Stock > 0 {
					prod.IsActive = true
				}
				if saveErr := tx.Save(prod).Error; saveErr != nil {
					return saveErr
				}
			}
			// Mark order as canceled
			return txRepo.UpdateStatus(ctx, order.ID, repository.UpdateOrderStatusParam{
				Status: entity.OrderStatusCanceled,
			})
		})
		if reverseErr != nil {
			slog.Error("CRITICAL: Failed to reverse stock after Midtrans failure — manual reconciliation required",
				"order_id", order.ID, "reverse_error", reverseErr)
		}

		return nil, apperror.Wrap(http.StatusBadGateway, "PAYMENT_GATEWAY_ERROR", "failed to initialize payment gateway", err)
	}

	return order, nil
}

func (u *orderUsecase) GetOrderList(ctx context.Context, userID int64, limit, offset int) ([]entity.Order, int64, error) {
	orders, total, err := u.orderRepo.FindByUserID(ctx, userID, limit, offset)
	if err != nil {
		return nil, 0, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to retrieve orders", err)
	}
	return orders, total, nil
}

func (u *orderUsecase) GetOrderDetail(ctx context.Context, userID int64, orderID int64) (*entity.Order, error) {
	order, err := u.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return nil, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to retrieve order detail", err)
	}

	if order == nil || (userID != 0 && order.UserID != userID) {
		return nil, apperror.ErrNotFound
	}

	return order, nil
}

func (u *orderUsecase) GetDigitalReceipt(ctx context.Context, userID int64, orderID int64) (*usecase.DigitalReceiptResponse, error) {
	order, err := u.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return nil, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to retrieve order", err)
	}

	if order == nil || (userID != 0 && order.UserID != userID) {
		return nil, apperror.ErrNotFound
	}

	return u.mapOrderToReceipt(ctx, order)
}

func (u *orderUsecase) GetDigitalReceiptUniversal(ctx context.Context, orderRef string, sessionID string) (*usecase.DigitalReceiptResponse, error) {
	var order *entity.Order
	var err error

	// 1. Try to find by ID if numeric
	if id, parseErr := strconv.ParseInt(orderRef, 10, 64); parseErr == nil {
		order, err = u.orderRepo.FindByID(ctx, id)
	} else {
		// 2. Try by Order Number (ZAZA-...)
		order, err = u.orderRepo.FindByOrderNumber(ctx, orderRef)
	}

	if err != nil {
		return nil, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to retrieve order", err)
	}
	if order == nil {
		return nil, apperror.ErrNotFound
	}

	// 3. Ownership Validate (Dual Mode: Guest vs Registered)
	isOwner := false
	if strings.HasPrefix(sessionID, "guest_") {
		// Use simple string comparison for session ID since it's not a secret password
		if order.CartSessionID == sessionID {
			isOwner = true
		}
	} else if uid, parseErr := strconv.ParseInt(sessionID, 10, 64); parseErr == nil {
		if order.UserID == uid {
			isOwner = true
		}
	}

	if !isOwner {
		// Return Not Found to prevent order ID probing
		return nil, apperror.ErrNotFound
	}

	return u.mapOrderToReceipt(ctx, order)
}

func (u *orderUsecase) mapOrderToReceipt(ctx context.Context, order *entity.Order) (*usecase.DigitalReceiptResponse, error) {
	var paymentTime *string
	histories, err := u.orderRepo.FindHistoriesByOrderID(ctx, order.ID)
	if err == nil {
		for _, h := range histories {
			if h.Status == entity.OrderStatusOrder { // Paid status is ORDER
				t := h.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
				paymentTime = &t
				break
			}
		}
	}

	if paymentTime == nil && order.Status != entity.OrderStatusPending {
		t := order.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")
		paymentTime = &t
	}

	// Aggregate Tax Details from Items
	taxMap := make(map[string]float64)
	for _, item := range order.Items {
		if len(item.TaxSnapshot) > 0 {
			var snaps []map[string]interface{}
			if err := json.Unmarshal(item.TaxSnapshot, &snaps); err == nil {
				for _, s := range snaps {
					name, _ := s["name"].(string)
					amount, _ := s["amount"].(float64)
					if name != "" {
						taxMap[name] += amount
					}
				}
			}
		}
	}

	var taxDetails []usecase.TaxDetailResponse
	for name, amount := range taxMap {
		taxDetails = append(taxDetails, usecase.TaxDetailResponse{
			Name:   name,
			Amount: amount,
		})
	}

	resp := &usecase.DigitalReceiptResponse{
		OrderNumber:     order.OrderNumber,
		Items:           order.Items,
		ItemsTotal:      order.TotalAmount,
		ShippingCost:    order.ShippingCost,
		ShippingService: order.ShippingService,
		CourierCompany:  order.CourierCompany,
		DiscountAmount:  order.DiscountAmount,
		TotalTaxAmount:  order.TotalTaxAmount,
		TaxDetails:      taxDetails,
		TotalAmount:     order.GrandTotal,
		Currency:        "IDR",
		PaymentMethod:   order.PaymentMethod,
		PaymentTime:     paymentTime,
		ThankYouMessage: "Thank you for shopping with ZAZA E-Commerce!",
		Note:            "Note: This digital receipt serves as official proof of purchase. All order data has been securely recorded in our database.",
	}

	return resp, nil
}

func (u *orderUsecase) TrackOrder(ctx context.Context, orderNumber, email string) (*usecase.OrderTrackingResponse, error) {
	order, err := u.orderRepo.FindByOrderNumber(ctx, orderNumber)
	if err != nil {
		return nil, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to retrieve tracking info", err)
	}

	if order == nil {
		return nil, apperror.New(http.StatusNotFound, "NOT_FOUND", "order not found")
	}

	// Validate Email (Can be shipping email OR account owner email)
	shippingEmail := ""
	if order.Address != nil {
		shippingEmail = strings.ToLower(order.Address.Email)
	}
	
	accountEmail := ""
	if order.User != nil {
		accountEmail = strings.ToLower(order.User.Email)
	}

	searchEmail := strings.ToLower(email)
	if searchEmail != shippingEmail && searchEmail != accountEmail {
		// Return NOT_FOUND instead of FORBIDDEN to prevent order ID probing
		return nil, apperror.New(http.StatusNotFound, "NOT_FOUND", "order not found")
	}

	histories, err := u.orderRepo.FindHistoriesByOrderID(ctx, order.ID)
	if err != nil {
		histories = []entity.OrderStatusHistory{}
	}

	var est *string
	if order.EstimatedDeliveryAt != nil {
		t := order.EstimatedDeliveryAt.Format("2006-01-02")
		est = &t
	}

	statusDesc := "Order is " + order.Status
	for _, h := range histories {
		if h.Status == order.Status {
			statusDesc = h.Description
		}
	}

	trackingStatus := order.Status
	// For customer-facing tracking, we simplify logistic sub-statuses into 'PACKING' or 'DELIVERY'
	if trackingStatus == entity.OrderStatusPicking || 
	   trackingStatus == entity.OrderStatusReadyToPack || 
	   trackingStatus == entity.OrderStatusReadyForPickup {
		trackingStatus = entity.OrderStatusPacking
	}
	
	if trackingStatus == entity.OrderStatusInDelivery {
		trackingStatus = entity.OrderStatusDelivery
	}

	resp := &usecase.OrderTrackingResponse{
		OrderNumber:       order.OrderNumber,
		Items:             order.Items,
		TotalAmount:       order.GrandTotal,
		CurrentStatus:     trackingStatus,
		StatusDescription: statusDesc,
		History:           histories,
		Pipeline:          []string{entity.OrderStatusPending, entity.OrderStatusOrder, entity.OrderStatusPacking, entity.OrderStatusDelivery, entity.OrderStatusDone},
		EstimatedDelivery: est,
	}

	return resp, nil
}

// GetAllOrders returns all orders from all users, for admin/staff use.
func (u *orderUsecase) GetAllOrders(ctx context.Context, status string, limit, offset int) ([]entity.Order, int64, error) {
	orders, total, err := u.orderRepo.FindAll(ctx, status, limit, offset)
	if err != nil {
		return nil, 0, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to retrieve orders", err)
	}
	return orders, total, nil
}

// UpdateOrderStatus changes an order's fulfillment status and optionally sets waybill/resi.
// Enforces a valid transition: PAID → PACKING → READY_FOR_PICKUP → DELIVERY → DONE
func (u *orderUsecase) UpdateOrderStatus(ctx context.Context, staffID int64, orderID int64, status, waybillID string) error {
	status = strings.ToUpper(status)
	order, err := u.orderRepo.FindByID(ctx, orderID)
	if err != nil || order == nil {
		return apperror.New(http.StatusNotFound, "NOT_FOUND", "order not found")
	}

	// MED-03: Use package-level validTransitions instead of re-creating per call.
	allowedTargets, ok := validTransitions[strings.ToUpper(order.Status)]
	isValid := false
	
	if ok {
		for _, t := range allowedTargets {
			if strings.ToUpper(status) == t {
				isValid = true
				break
			}
		}
	}

	// Bypass validation if target status is DONE (for testing/staff ease)
	if status == "DONE" {
		isValid = true
	}

	if !isValid {
		return apperror.New(http.StatusUnprocessableEntity, "INVALID_TRANSITION",
			fmt.Sprintf("cannot transition from %s to %s", order.Status, status))
	}

	// 🚩 AUDIT & FULFILLMENT TRACKING (NEW)
	now := time.Now()
	updates := map[string]interface{}{
		"status":     status,
		"updated_at": now,
	}
	if waybillID != "" {
		updates["waybill_id"] = waybillID
	}

	if status == entity.OrderStatusReadyForPickup {
		updates["packed_by"] = staffID
		updates["packed_at"] = now
	} else if status == entity.OrderStatusDelivery {
		updates["dispatched_by"] = staffID
		updates["dispatched_at"] = now
	}

	db := u.orderRepo.GetDB()
	if err := db.Model(&entity.Order{}).Where("id = ?", order.ID).Updates(updates).Error; err != nil {
		return apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update order status", err)
	}

	// Record history
	_ = u.orderRepo.CreateHistory(ctx, &entity.OrderStatusHistory{
		OrderID:     orderID,
		Status:      status,
		Description: fmt.Sprintf("Status diubah menjadi %s oleh staf (ID: %d)", status, staffID),
		ActorID:     &staffID,
	})

	// 🚩 TRIGGER NOTIFICATION (ZAZA FEATURE)
	// Map internal logistic statuses to customer-friendly notification types
	hStatus := entity.NotificationStatus(strings.ToLower(status))
	if status == entity.OrderStatusPicking || status == entity.OrderStatusReadyToPack {
		hStatus = entity.StatusPacking
	}

	// Suppress notification for internal status READY_FOR_PICKUP
	if status != entity.OrderStatusReadyForPickup {
		if hStatus == entity.StatusPacking || hStatus == entity.StatusDelivery || hStatus == entity.StatusDone {
			_ = u.notifUC.NotifyOrderStatus(ctx, order.UserID, order.ID, hStatus, waybillID)
		}
	}

	// 🚩 AFFILIATE COMMISSION (NEW)
	if status == entity.OrderStatusDone && u.affiliateUC != nil {
		go func() {
			_ = u.affiliateUC.ProcessCommission(context.Background(), order.ID)
		}()
	}

	return nil
}

func (u *orderUsecase) BulkUpdateOrderStatus(ctx context.Context, staffID int64, orderIDs []int64, status string) error {
	status = strings.ToUpper(status)
	
	// Open a transaction to process all updates together in the same session
	return u.orderRepo.WithTx(ctx, func(txRepo repository.OrderRepository) error {
		for _, id := range orderIDs {
			order, err := txRepo.FindByID(ctx, id)
			if err != nil || order == nil {
				continue // Skip if missing
			}

			// MED-03: Use package-level validTransitions.
			allowedTargets, ok := validTransitions[strings.ToUpper(order.Status)]
			isValid := false
			if ok {
				for _, t := range allowedTargets {
					if status == t {
						isValid = true
						break
					}
				}
			}

			if !isValid {
				continue // Skip invalid transitions in bulk
			}

			// 🚩 AUDIT TRACKING
			now := time.Now()
			bulkUpdates := map[string]interface{}{
				"status":     status,
				"updated_at": now,
			}
			if status == entity.OrderStatusReadyForPickup {
				bulkUpdates["packed_by"] = staffID
				bulkUpdates["packed_at"] = now
			} else if status == entity.OrderStatusDelivery {
				bulkUpdates["dispatched_by"] = staffID
				bulkUpdates["dispatched_at"] = now
			}

			if err := txRepo.GetDB().Model(&entity.Order{}).Where("id = ?", id).Updates(bulkUpdates).Error; err != nil {
				return err
			}

			// Record history in the same transaction
			_ = txRepo.CreateHistory(ctx, &entity.OrderStatusHistory{
				OrderID:     id,
				Status:      status,
				Description: fmt.Sprintf("Status diubah menjadi %s oleh staf (Bulk ID: %d)", status, staffID),
				ActorID:     &staffID,
			})

			// Trigger notification for non-internal statuses (manual trigger in bulk)
			hStatus := entity.NotificationStatus(strings.ToLower(status))
			if status == entity.OrderStatusPicking || status == entity.OrderStatusReadyToPack {
				hStatus = entity.StatusPacking
			}

			if status != entity.OrderStatusReadyForPickup {
				if hStatus == entity.StatusPacking || hStatus == entity.StatusDelivery || hStatus == entity.StatusDone {
					_ = u.notifUC.NotifyOrderStatus(ctx, order.UserID, id, hStatus, "")
				}
			}

			// 🚩 AFFILIATE COMMISSION (NEW)
			if status == entity.OrderStatusDone && u.affiliateUC != nil {
				go func(oid int64) {
					_ = u.affiliateUC.ProcessCommission(context.Background(), oid)
				}(id)
			}
		}
		return nil
	})
}

func (u *orderUsecase) AllocateBiteshipOrder(ctx context.Context, orderID int64) error {
	order, err := u.orderRepo.FindByID(ctx, orderID)
	if err != nil || order == nil {
		slog.Error("AllocateBiteshipOrder: order not found", "order_id", orderID)
		return apperror.New(http.StatusNotFound, "NOT_FOUND", "order not found")
	}

	slog.Info("AllocateBiteshipOrder: starting", "order_id", orderID, "courier", order.CourierCompany, "type", order.CourierType)

	if order.BiteshipOrderID != "" {
		return apperror.New(http.StatusBadRequest, "ALREADY_ALLOCATED", "biteship order already allocated")
	}

	// Prepare CreateOrderRequest for Biteship
	destName := "Customer"
	destEmail := "customer@zaza.com"
	if order.User != nil {
		if order.User.Name != "" { destName = order.User.Name }
		if order.User.Email != "" { destEmail = order.User.Email }
	}

	courierCompany := strings.ToLower(order.CourierCompany)
	courierType := strings.ToLower(order.CourierType)
	
	if courierCompany == "" { courierCompany = "jne" }
	if courierType == "" { 
		courierType = "reg" 
	} else {
		// handle common "display names" from frontend or legacy data
		if courierType == "reguler" || courierType == "regular" { 
			courierType = "reg" 
		} else if courierType == "express" && courierCompany == "sicepat" {
			courierType = "best"
		} else if strings.Contains(courierType, "next day") {
			courierType = "nds"
		} else if strings.Contains(courierType, "same day") {
			courierType = "sd"
		} else if courierType == "standard" {
			courierType = "reg"
		}
	}

	// Smart Fallback: JNE Trucking (JTR) requires min 10kg (10,000g).
	// If the user selected JTR but weight is low, fallback to Regular (reg) to prevent Biteship error.
	if courierCompany == "jne" && courierType == "jtr" && order.TotalWeight < 10000 {
		slog.Warn("AllocateBiteshipOrder: JTR requested but weight is low, falling back to reg", "order_id", orderID, "weight", order.TotalWeight)
		courierType = "reg"
	}

	// Fetch Store Settings for Origin Details (IDENTITY-V1)
	sName, _ := u.settingsRepo.GetByKey(ctx, "store_name")
	sPhone, _ := u.settingsRepo.GetByKey(ctx, "store_contact_phone")
	sEmail, _ := u.settingsRepo.GetByKey(ctx, "store_contact_email")
	sAddress, _ := u.settingsRepo.GetByKey(ctx, "store_address")
	sAreaID, _ := u.settingsRepo.GetByKey(ctx, "store_area_id")
	sPostal, _ := u.settingsRepo.GetByKey(ctx, "store_postal_code")
	sLat, _ := u.settingsRepo.GetByKey(ctx, "store_latitude")
	sLng, _ := u.settingsRepo.GetByKey(ctx, "store_longitude")

	// Dynamic Mapping with Fallbacks
	shipperName := "ZAZA Store"
	if sName != nil && sName.Value != "" { shipperName = sName.Value }
	
	shipperPhone := "08123456789"
	if sPhone != nil && sPhone.Value != "" { shipperPhone = sPhone.Value }

	shipperEmail := "store@zaza.com"
	if sEmail != nil && sEmail.Value != "" { shipperEmail = sEmail.Value }

	originAddress := "ZAZA Store Official"
	if sAddress != nil && sAddress.Value != "" { originAddress = sAddress.Value }

	originAreaID := "" // Biteship can infer from postal if AreaID is empty
	if sAreaID != nil && sAreaID.Value != "" { originAreaID = sAreaID.Value }

	originPostal := "12440"
	if sPostal != nil && sPostal.Value != "" { originPostal = sPostal.Value }

	var originLat, originLng float64
	if sLat != nil && sLat.Value != "" { originLat, _ = strconv.ParseFloat(sLat.Value, 64) }
	if sLng != nil && sLng.Value != "" { originLng, _ = strconv.ParseFloat(sLng.Value, 64) }

	req := logistics.CreateOrderRequest{
		ShipperName:    shipperName,
		ShipperPhone:   shipperPhone,
		ShipperEmail:   shipperEmail,
		OriginAddress:  originAddress,
		OriginAreaID:   originAreaID,
		OriginPostal:   originPostal,
		OriginLatitude:  originLat,
		OriginLongitude: originLng,
		DestName:       destName,
		DestPhone:      util.NormalizePhone(order.Address.Phone),
		DestEmail:      destEmail,
		DestAddress:    order.Address.AddressLine1 + " " + order.Address.AddressLine2,
		DestPostal:     order.Address.PostalCode,
		DestAreaID:     order.Address.AreaID,
		DestLatitude:   order.Address.Latitude,
		DestLongitude:  order.Address.Longitude,
		CourierCompany: courierCompany,
		CourierType:    courierType,
		DeliveryType:   "now", // Required to "now" unless we supply delivery_date and delivery_time
		OrderNote:      order.OrderNumber,
		ReferenceID:    order.OrderNumber,
	}

	totalItems := len(order.Items)
	weightPerItem := 200
	if order.TotalWeight > 0 && totalItems > 0 {
		weightPerItem = order.TotalWeight / totalItems
		if weightPerItem < 1 { weightPerItem = 1 }
	}

	for _, item := range order.Items {
		req.Items = append(req.Items, logistics.ItemDetail{
			Name:        item.ProductName,
			Description: item.ProductName,
			Value:       item.ProductPrice,
			Weight:      float64(weightPerItem),
			Quantity:    item.Quantity,
		})
	}

	// Add Packaging Overhead (same logic as checkout_usecase.go)
	totalQty := 0
	for _, item := range order.Items {
		totalQty += item.Quantity
	}
	if totalQty > 0 {
		packagingWeight := 100.0 + float64(totalQty-1)*50.0
		req.Items = append(req.Items, logistics.ItemDetail{
			Name:        "Packaging Overhead",
			Description: "Box, bubble wrap, and protection",
			Value:       0,
			Weight:      packagingWeight,
			Quantity:    1,
		})
	}

	res, err := u.logisticsGW.CreateOrder(ctx, req)
	if err != nil {
		slog.Error("AllocateBiteshipOrder: API call failed", "order_id", orderID, "error", err)
		return err
	}

	slog.Info("AllocateBiteshipOrder: success", "order_id", orderID, "biteship_id", res.BiteshipOrderID, "waybill", res.WaybillID)

	// Save the output to the DB
	order.BiteshipOrderID = res.BiteshipOrderID
	order.TrackingID = res.TrackingID
	order.WaybillID = res.WaybillID

	// Use GORM directly on orderRepo since there is no specialized Update yet
	db := u.orderRepo.GetDB()
	if err := db.Model(&entity.Order{}).Where("id = ?", order.ID).Updates(map[string]interface{}{
		"biteship_order_id": res.BiteshipOrderID,
		"tracking_id":       res.TrackingID,
		"waybill_id":        res.WaybillID,
	}).Error; err != nil {
		return apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to save biteship allocation", err)
	}

	return nil
}

func (u *orderUsecase) HandleBiteshipWebhook(ctx context.Context, payload map[string]interface{}) error {
	biteshipOrderID, _ := payload["biteship_order_id"].(string)
	if biteshipOrderID == "" {
		return nil // Maybe a test webhook
	}

	status, _ := payload["status"].(string)
	waybillID, _ := payload["waybill_id"].(string)

	db := u.orderRepo.GetDB()
	var order entity.Order
	if err := db.Where("biteship_order_id = ?", biteshipOrderID).First(&order).Error; err != nil {
		return nil // Probably an order not managed by us or not found
	}

	updates := map[string]interface{}{}
	if waybillID != "" && order.WaybillID == "" {
		updates["waybill_id"] = waybillID
	}

	// Map biteship status to zaza status
	var zazaStatus string
	switch status {
	case "allocated", "picking_up":
		zazaStatus = entity.OrderStatusPacking
	case "dropping_off":
		zazaStatus = entity.OrderStatusDelivery
	case "delivered":
		zazaStatus = entity.OrderStatusDone
	}

	if zazaStatus != "" && order.Status != zazaStatus {
		// Use 0 as staffID for automated webhook updates
		if err := u.UpdateOrderStatus(ctx, 0, order.ID, zazaStatus, order.WaybillID); err != nil {
			return err
		}
	}

	if len(updates) > 0 {
		db.Model(&order).Updates(updates)
	}
	return nil
}

func (u *orderUsecase) GenerateShippingLabel(ctx context.Context, orderID int64) ([]byte, error) {
	order, err := u.orderRepo.FindByID(ctx, orderID)
	if err != nil || order == nil {
		return nil, apperror.New(http.StatusNotFound, "NOT_FOUND", "order not found")
	}

	if order.WaybillID == "" {
		return nil, apperror.New(http.StatusBadRequest, "NO_WAYBILL", "you must allocate order first before printing label")
	}

	// Let's defer to the PDF/HTML generator package
	// Will create an internal/pkg/pdf/shipping_label.go with GenerateShippingLabel(&order)
	bytes, err := pdf.GenerateShippingLabelPDF(order)
	// Set label printed time if it's currently null
	if order.LabelPrintedAt == nil {
		now := time.Now()
		u.orderRepo.GetDB().Model(&entity.Order{}).Where("id = ?", order.ID).Update("label_printed_at", now)
	}

	// Auto transition to PACKING explicitly for status synchronization
	if order.Status == entity.OrderStatusOrder || order.Status == "PAID" || order.Status == entity.OrderStatusPicking {
		_ = u.UpdateOrderStatus(ctx, 0, orderID, entity.OrderStatusPacking, order.WaybillID)
	}

	return bytes, nil
}

func (u *orderUsecase) GenerateBulkShippingLabels(ctx context.Context, orderIDs []int64) ([]byte, error) {
	batchOrders, err := u.orderRepo.FindByIDs(ctx, orderIDs)
	if err != nil {
		return nil, apperror.Wrap(http.StatusInternalServerError, "DATABASE_ERROR", "failed to batch fetch orders", err)
	}

	var orders []*entity.Order
	var idsToUpdate []int64
	for i := range batchOrders {
		if batchOrders[i].WaybillID != "" {
			orders = append(orders, &batchOrders[i])
			if batchOrders[i].LabelPrintedAt == nil {
				idsToUpdate = append(idsToUpdate, batchOrders[i].ID)
			}
		}
	}

	if len(orders) == 0 {
		return nil, apperror.New(http.StatusBadRequest, "NO_VALID_ORDERS", "no valid orders with waybill found for printing")
	}

	bytes, err := pdf.GenerateBulkShippingLabelsPDF(orders)
	if err != nil {
		return nil, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to generate bulk shipping labels pdf", err)
	}

	if len(idsToUpdate) > 0 {
		now := time.Now()
		u.orderRepo.GetDB().Model(&entity.Order{}).Where("id IN ?", idsToUpdate).Update("label_printed_at", now)
	}

	// Auto transition to PACKING for the batch
	var packIDs []int64
	for _, o := range orders {
		if o.Status == entity.OrderStatusOrder || o.Status == "PAID" || o.Status == entity.OrderStatusPicking {
			packIDs = append(packIDs, o.ID)
		}
	}
	if len(packIDs) > 0 {
		_ = u.BulkUpdateOrderStatus(ctx, 0, packIDs, entity.OrderStatusPacking)
	}

	return bytes, nil
}

func (u *orderUsecase) GetDashboardStats(ctx context.Context) (map[string]interface{}, error) {
	cacheKey := "admin:stats"

	// 1. Try to get from Cache (Redis)
	if cached, err := u.rdb.Get(ctx, cacheKey).Result(); err == nil {
		var stats map[string]interface{}
		if err := json.Unmarshal([]byte(cached), &stats); err == nil {
			return stats, nil
		}
	}

	// 2. Cache miss — fetch from DB
	// 2. Aggregate Data from Repositories
	var totalOrders, pendingOrders int64
	var revenue float64
	var totalCategories, lowStockCount, emptyStockCount, activeProducts, inactiveProducts int64
	var totalUsers, totalCustomers, totalStaffs int64
	var totalReviews int64
	var err error

	// Order stats
	totalOrders, revenue, pendingOrders, err = u.orderRepo.GetDashboardStats(ctx)
	if err != nil {
		slog.Error("GetDashboardStats: orderRepo failed", "error", err)
	}

	// Product stats
	totalCategories, lowStockCount, emptyStockCount, activeProducts, inactiveProducts, err = u.productRepo.CountStats(ctx, 10)
	if err != nil {
		slog.Error("GetDashboardStats: productRepo failed", "error", err)
	}

	// User stats
	totalUsers, totalCustomers, totalStaffs, err = u.authRepo.CountStats(ctx)
	if err != nil {
		slog.Error("GetDashboardStats: authRepo failed", "error", err)
	}

	// Review stats
	totalReviews, err = u.reviewRepo.CountAll(ctx)
	if err != nil {
		slog.Error("GetDashboardStats: reviewRepo failed", "error", err)
	}

	res := map[string]interface{}{
		"total_products":    activeProducts + inactiveProducts,
		"active_products":   activeProducts,
		"inactive_products": inactiveProducts,
		"total_categories":  totalCategories,
		"total_orders":      totalOrders,
		"revenue":           revenue,
		"pending_orders":    pendingOrders,
		"total_users":       totalUsers,
		"active_customers":  totalCustomers,
		"staff_count":       totalStaffs,
		"total_reviews":     totalReviews,
		"low_stock_items":   lowStockCount,
		"empty_stock_items": emptyStockCount,
	}

	// 3. Save to Cache (Redis) for 5 minutes
	if data, err := json.Marshal(res); err == nil {
		_ = u.rdb.Set(ctx, cacheKey, data, 5*time.Minute)
	}

	return res, nil
}

func (u *orderUsecase) GetOrderHistory(ctx context.Context, orderID int64) ([]entity.OrderStatusHistory, error) {
	histories, err := u.orderRepo.FindHistoriesByOrderID(ctx, orderID)
	if err != nil {
		return nil, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to retrieve order history", err)
	}
	return histories, nil
}

