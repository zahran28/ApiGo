package usecase

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"zaza/internal/config"
	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	"zaza/internal/domain/usecase"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/logistics"
	"zaza/internal/pkg/midtrans"
	"zaza/internal/pkg/util"
)

const (
	checkoutSessionTTL    = 10 * time.Minute
	checkoutRedisPrefix   = "checkout:"
)

type checkoutUsecase struct {
	redis       *redis.Client
	orderRepo   repository.OrderRepository
	addressRepo repository.AddressRepository
	cartRepo    repository.CartRepository
	productRepo repository.ProductRepository
	logisticsGW logistics.Gateway
	paymentGW   midtrans.PaymentGateway
	authRepo    repository.AuthRepository
	voucherUC     usecase.VoucherUsecase
	taxConfigRepo repository.TaxConfigRepository
	settingsRepo  repository.StoreSettingsRepository
	cfg           *config.Config
}

func NewCheckoutUsecase(
	rdb *redis.Client,
	orderRepo repository.OrderRepository,
	addressRepo repository.AddressRepository,
	cartRepo repository.CartRepository,
	productRepo repository.ProductRepository,
	logisticsGW logistics.Gateway,
	paymentGW midtrans.PaymentGateway,
	authRepo repository.AuthRepository,
	voucherUC usecase.VoucherUsecase,
	taxConfigRepo repository.TaxConfigRepository,
	settingsRepo repository.StoreSettingsRepository,
	cfg *config.Config,
) usecase.CheckoutUsecase {
	return &checkoutUsecase{
		redis:         rdb,
		orderRepo:     orderRepo,
		addressRepo:   addressRepo,
		cartRepo:      cartRepo,
		productRepo:   productRepo,
		logisticsGW:   logisticsGW,
		paymentGW:     paymentGW,
		authRepo:      authRepo,
		voucherUC:     voucherUC,
		taxConfigRepo: taxConfigRepo,
		settingsRepo:  settingsRepo,
		cfg:           cfg,
	}
}

// redisKey returns the Redis key for a user's checkout session.
func redisKey(sessionID string) string {
	return fmt.Sprintf("%s%s", checkoutRedisPrefix, sessionID)
}

// saveSession persists the checkout session to Redis.
func (u *checkoutUsecase) saveSession(ctx context.Context, session *usecase.CheckoutSession) error {
	data, err := json.Marshal(session)
	if err != nil {
		return err
	}
	return u.redis.Set(ctx, redisKey(session.SessionID), data, checkoutSessionTTL).Err()
}

// loadSession reads the checkout session from Redis.
func (u *checkoutUsecase) loadSession(ctx context.Context, sessionID string) (*usecase.CheckoutSession, error) {
	data, err := u.redis.Get(ctx, redisKey(sessionID)).Result()
	if err == redis.Nil {
		return nil, nil // no session
	}
	if err != nil {
		return nil, err
	}
	var session usecase.CheckoutSession
	if err := json.Unmarshal([]byte(data), &session); err != nil {
		return nil, err
	}
	return &session, nil
}

// ─── Stage 1: SubmitAddress ─────────────────────────────────────────────────

func (u *checkoutUsecase) SubmitAddress(ctx context.Context, sessionID string, req usecase.SubmitAddressRequest) (*usecase.CheckoutSession, error) {
	var addrSession usecase.CheckoutSessionAddress
	var userID int64
	if !strings.HasPrefix(sessionID, "guest_") {
		parsed, _ := strconv.ParseInt(sessionID, 10, 64)
		userID = parsed
	}

	if req.AddressID > 0 && userID > 0 {
		// Reuse saved address for logged-in user
		addr, err := u.addressRepo.FindByID(ctx, req.AddressID)
		if err != nil {
			return nil, err
		}
		if addr == nil || addr.UserID != userID {
			return nil, apperror.New(http.StatusBadRequest, "BAD_REQUEST", "invalid address selected")
		}
		addrSession = usecase.CheckoutSessionAddress{
			AddressID:     addr.ID,
			RecipientName: addr.Recipient,
			Phone:         addr.Phone,
			Email:         addr.Email,
			AddressLine:   addr.AddressLine1,
			AreaID:        addr.AreaID,
			Province:      addr.Province,
			City:          addr.City,
			PostalCode:    addr.PostalCode,
			Country:       addr.Country,
		}
	} else {
		// Additional Validation for Logged-in Users
		if userID > 0 {
			// LOG-V2: We no longer enforce strict email matching. 
			// This allows logged-in users to specify a different recipient email 
			// (useful for gifting or using secondary emails).
			// The order remains internally linked to the authenticated userID.
		}

		// Use inline address input
		if req.RecipientName == "" || req.Phone == "" || req.AddressLine == "" {
			return nil, apperror.New(http.StatusBadRequest, "BAD_REQUEST", "recipient_name, phone, and address_line are required")
		}
		country := req.Country
		if country == "" {
			country = "ID"
		}

		var province, city string
		if req.AreaID != "" {
			area, err := u.logisticsGW.GetAreaByID(ctx, req.AreaID)
			if err == nil && area != nil {
				province = area.Province
				city = area.City
			}
		}

		addrSession = usecase.CheckoutSessionAddress{
			RecipientName: req.RecipientName,
			Phone:         util.NormalizePhone(req.Phone),
			Email:         req.Email,
			AddressLine:   req.AddressLine,
			AreaID:        req.AreaID,
			Province:      province,
			City:          city,
			PostalCode:    req.PostalCode,
			Country:       country,
		}
	}

	// Validate cart is not empty
	cartItems, err := u.cartRepo.GetItems(ctx, sessionID)
	if err != nil {
		return nil, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch cart", err)
	}
	if len(cartItems) == 0 {
		return nil, apperror.ErrCartEmpty
	}

	// MED-V2-09: Preserve existing idempotency key to prevent bypassing
	var idempotencyKey string
	if existingSession, err := u.loadSession(ctx, sessionID); err == nil && existingSession != nil {
		idempotencyKey = existingSession.IdempotencyKey
	}
	if idempotencyKey == "" {
		idempotencyKey = uuid.New().String()
	}

	session := &usecase.CheckoutSession{
		SessionID:      sessionID,
		UserID:         userID,
		Step:           1,
		Address:        &addrSession,
		IdempotencyKey: idempotencyKey,
		CreatedAt:      time.Now(),
	}

	if err := u.saveSession(ctx, session); err != nil {
		return nil, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to save checkout session", err)
	}

	return session, nil
}

// ─── Stage 2: GetShippingRates + SelectShipping ─────────────────────────────

func (u *checkoutUsecase) GetShippingRates(ctx context.Context, sessionID string) ([]logistics.RateResponse, error) {
	session, err := u.loadSession(ctx, sessionID)
	if err != nil {
		return nil, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to load session", err)
	}
	if session == nil {
		return nil, apperror.New(http.StatusGone, "SESSION_EXPIRED", "checkout session expired, please restart")
	}
	if session.Address == nil {
		return nil, apperror.New(http.StatusBadRequest, "BAD_REQUEST", "address not set yet")
	}

	// Fetch cart items for weight/dimensions
	cartItems, err := u.cartRepo.GetItems(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	// HIGH-V2-02: Batch fetch products to avoid N+1 queries.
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

	var items []logistics.ItemDetail
	var totalQty int
	for _, ci := range cartItems {
		totalQty += ci.Quantity
		
		cleanID := strings.Split(ci.ProductID, ":")[0]
		prod, ok := productMap[cleanID]
		if !ok || prod == nil {
			return nil, apperror.New(http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("product not found: %s", cleanID))
		}
		
		name := prod.Name
		if parts := strings.Split(ci.ProductID, ":"); len(parts) > 1 {
			name = fmt.Sprintf("%s (Size: %s)", prod.Name, parts[1])
		}

		value := prod.Price
		weight := 200.0 // default 200g
		description := "General Product"
		if prod.Description != "" {
			description = prod.Description
		}
		if prod.Weight > 0 {
			weight = float64(prod.Weight)
		}

		items = append(items, logistics.ItemDetail{
			Name:        name,
			Description: description,
			Value:       value,
			Weight:      weight,
			Quantity:    ci.Quantity,
			Length: 10, Width: 10, Height: 10,
		})
	}

	// Calculate Packaging Weight: 100g base + (N-1)*50g extra
	if totalQty > 0 {
		packagingWeight := 100.0 + float64(totalQty-1)*50.0
		items = append(items, logistics.ItemDetail{
			Name:        "Packaging Overhead",
			Description: "Box, bubble wrap, and protection",
			Value:       0,
			Weight:      packagingWeight,
			Quantity:    1,
			Length: 1, Width: 1, Height: 1,
		})
	}

	// Determine Origin Postal Code (IDENTITY-V1)
	originPostal := u.cfg.WarehousePostalCode
	if sP, err := u.settingsRepo.GetByKey(ctx, "store_postal_code"); err == nil && sP != nil && sP.Value != "" {
		originPostal = sP.Value
	}

	rateReq := logistics.RateRequest{
		OriginPostal:      originPostal,
		DestinationAreaID: session.Address.AreaID,
		DestinationPostal: session.Address.PostalCode,
		Couriers:          "jne,sicepat,tiki,anteraja",
		Items:             items,
	}

	rates, err := u.logisticsGW.GetRates(ctx, rateReq)
	if err != nil {
		return nil, apperror.Wrap(http.StatusBadGateway, "LOGISTICS_ERROR", "failed to fetch shipping rates", err)
	}

	// Update session step
	session.Step = 2
	_ = u.saveSession(ctx, session)

	return rates, nil
}

func (u *checkoutUsecase) SelectShipping(ctx context.Context, sessionID string, req usecase.SelectShippingRequest) (*usecase.CheckoutSession, error) {
	session, err := u.loadSession(ctx, sessionID)
	if err != nil {
		return nil, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to load session", err)
	}
	if session == nil {
		return nil, apperror.New(http.StatusGone, "SESSION_EXPIRED", "checkout session expired, please restart")
	}

	session.Shipping = &usecase.CheckoutSessionShipping{
		CourierCompany: req.CourierCompany,
		CourierType:    req.CourierType,
		ServiceName:    req.ServiceName,
		Price:          req.Price,
		Duration:       req.Duration,
	}
	session.Step = 2

	if err := u.saveSession(ctx, session); err != nil {
		return nil, err
	}

	return session, nil
}

// ─── Stage 3: SubmitPayment ─────────────────────────────────────────────────

func (u *checkoutUsecase) SubmitPayment(ctx context.Context, sessionID string, req usecase.SubmitPaymentRequest) (*usecase.PaymentResult, error) {
	slog.Debug("[PAY] SubmitPayment received", "sessionID", sessionID, "method", req.PaymentMethod)

	session, err := u.loadSession(ctx, sessionID)
	if err != nil {
		return nil, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to load session", err)
	}
	if session == nil {
		return nil, apperror.New(http.StatusGone, "SESSION_EXPIRED", "checkout session expired, please restart")
	}
	if session.Address == nil || session.Shipping == nil {
		return nil, apperror.New(http.StatusBadRequest, "BAD_REQUEST", "complete address and shipping selection first")
	}

	// Idempotency Check (Enterprise #4)
	idemKey := "idempotency:checkout:" + session.IdempotencyKey
	locked, err := u.redis.SetNX(ctx, idemKey, "1", 24*time.Hour).Result()
	if err != nil || !locked {
		// If lock wasn't acquired, this session has already been submitted
		return nil, apperror.New(http.StatusConflict, "PAYMENT_IN_PROGRESS", "This checkout has already been processed or is currently in progress")
	}

	// Resolve the User ID (create guest if necessary)
	var finalUserID int64
	slog.Debug("resolving user for payment", "sessionID", sessionID)
	
	if strings.HasPrefix(sessionID, "guest_") {
		uRec, err := u.authRepo.GetByEmail(ctx, session.Address.Email)
		if err == nil && uRec != nil {
			// HIGH-17: If user exists AND has a password (it's a real account), require login
			if uRec.Password != nil && *uRec.Password != "" {
				return nil, apperror.New(http.StatusUnauthorized, "LOGIN_REQUIRED", "Email ini sudah terdaftar. Silakan login terlebih dahulu untuk melanjutkan pesanan.")
			}
			finalUserID = uRec.ID
			slog.Debug("found existing guest user", "userID", finalUserID)
		} else {
			guestUser := &entity.User{
				Name:     session.Address.RecipientName,
				Email:    session.Address.Email,
				Role:     "customer",
				IsActive: true,
			}
			if err := u.authRepo.CreateUser(ctx, guestUser); err != nil {
				return nil, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to auto-create guest user", err)
			}
			finalUserID = guestUser.ID
			slog.Debug("created new guest user", "userID", finalUserID)
		}
	} else {
		parsed, _ := strconv.ParseInt(sessionID, 10, 64)
		finalUserID = parsed
		slog.Debug("using logged-in user", "userID", finalUserID)
	}

	// Resolve Address ID
	var addressID int64
	slog.Debug("resolving address", "finalUserID", finalUserID, "sessionUserID", session.UserID, "sessionAddrID", session.Address.AddressID)
	
	if session.Address.AddressID > 0 && finalUserID == session.UserID {
		addressID = session.Address.AddressID
	} else {
		newAddr := &entity.Address{
			UserID:       finalUserID,
			Title:        "Checkout Address",
			Recipient:    session.Address.RecipientName,
			Phone:        session.Address.Phone,
			Email:        session.Address.Email,
			AddressLine1: session.Address.AddressLine,
			AreaID:       session.Address.AreaID,
			ProvinceID:   "-",
			Province:     session.Address.Province,
			CityID:       "-",
			City:         session.Address.City,
			PostalCode:   session.Address.PostalCode,
			Country:      session.Address.Country,
		}

		// MED-05: Prevent unlimited address records per user (cap at 20)
		if finalUserID > 0 {
			count, err := u.addressRepo.Count(ctx, finalUserID)
			if err == nil && count >= 20 {
				// Search for any existing address to reuse as fallback if identical check fails
				latest, lErr := u.addressRepo.GetDefault(ctx, finalUserID)
				if lErr == nil && latest != nil {
					slog.Warn("address limit reached for user, reusing default address", "userID", finalUserID, "limit", 20)
					addressID = latest.ID
				}
			}

			if addressID == 0 {
				// Try to reuse existing identical address for registered users
				match, err := u.addressRepo.FindIdentical(ctx, finalUserID, newAddr)
				if err == nil && match != nil {
					slog.Debug("reusing existing identical address", "addressID", match.ID, "userID", finalUserID)
					addressID = match.ID
				}
			}
		}

		if addressID == 0 {
			if err := u.addressRepo.Create(ctx, newAddr); err != nil {
				return nil, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to save checkout address: "+err.Error(), err)
			}
			addressID = newAddr.ID
		}
	}

	// 1. Fetch cart items
	cartItems, err := u.cartRepo.GetItems(ctx, sessionID)
	if err != nil {
		return nil, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch cart", err)
	}
	if len(cartItems) == 0 {
		return nil, apperror.ErrCartEmpty
	}

	orderNumber := fmt.Sprintf("ZAZA-%s-%s", time.Now().Format("20060102"), strings.ToUpper(uuid.New().String()[:5]))

	// Use shipping directly in IDR
	shippingCostIDR := session.Shipping.Price

	// MED-V2-10: Clean up any previous PENDING orders for this session to free up voucher usage
	// and prevent stale orders from cluttering the user dashboard.
	var oldOrders []entity.Order
	if err := u.orderRepo.GetDB().Where("cart_session_id = ? AND status = ?", sessionID, entity.OrderStatusPending).Find(&oldOrders).Error; err == nil {
		for _, old := range oldOrders {
			slog.Info("Canceling stale pending order for same session", "orderID", old.ID, "sessionID", sessionID)
			u.orderRepo.UpdateStatus(ctx, old.ID, repository.UpdateOrderStatusParam{
				Status: "CANCELED",
			})
			// Add history
			u.orderRepo.CreateHistory(ctx, &entity.OrderStatusHistory{
				OrderID:     old.ID,
				Status:      "CANCELED",
				Description: "Order canceled by system because a new checkout attempt was started for this session.",
			})
		}
	}

	order := &entity.Order{
		OrderNumber:     orderNumber,
		UserID:          finalUserID,
		AddressID:       addressID,
		Status:          entity.OrderStatusPending,
		ShippingService: session.Shipping.ServiceName,
		ShippingCost:    shippingCostIDR, // Store as IDR
		CourierCompany:  session.Shipping.CourierCompany,
		CourierType:     session.Shipping.CourierType,
		PaymentMethod:   req.PaymentMethod,
		IdempotencyKey:  session.IdempotencyKey,
		CartSessionID:   sessionID,
		AffiliateCode:   req.AffiliateCode,
	} 

	// Fetch active taxes
	activeTaxes, err := u.taxConfigRepo.FindAll(ctx, true)
	if err != nil {
		slog.Error("[Checkout] Failed to fetch taxes", "error", err)
	}

	var orderItems []entity.OrderItem
	var totalAmount float64 // This will be in IDR
	var midtransItems []midtrans.ItemDetail
	var totalWeight int
	var totalQty int

	// Batch fetch all products to solve N+1 issue (HIGH-01)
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

	for _, cItem := range cartItems {
		totalQty += cItem.Quantity
		cleanID := strings.Split(cItem.ProductID, ":")[0]
		
		prod, ok := productMap[cleanID]
		if !ok || prod == nil {
			return nil, apperror.New(http.StatusBadRequest, "BAD_REQUEST", "product in cart not found: "+cleanID)
		}
		
		itemWeight := 200 // default 200g
		if prod.Weight > 0 {
			itemWeight = prod.Weight
		}
		totalWeight += itemWeight * cItem.Quantity

		// Prepare Size if exists in ProductID (format UUID:SIZE)
		size := ""
		parts := strings.Split(cItem.ProductID, ":")
		if len(parts) > 1 {
			size = parts[1]
		}

		subtotal := float64(cItem.Quantity) * prod.Price
		
		// Apply taxes
		var itemTaxAmount float64
		var itemTaxSnapshots []map[string]interface{}
		
		for _, tax := range activeTaxes {
			apply := false
			if tax.ApplyTo == entity.TaxApplyToAll {
				apply = true
			} else if tax.ApplyTo == entity.TaxApplyToCategory && prod.CategoryID != nil {
				var cats []string
				if err := json.Unmarshal(tax.CategoryIDs, &cats); err == nil {
					catStr := prod.CategoryID.String()
					for _, c := range cats {
						if c == catStr {
							apply = true
							break
						}
					}
				}
			} else if tax.ApplyTo == entity.TaxApplyToProduct {
				var prods []string
				if err := json.Unmarshal(tax.ProductIDs, &prods); err == nil {
					prodStr := prod.ID.String()
					for _, p := range prods {
						if p == prodStr {
							apply = true
							break
						}
					}
				}
			}
			
			if apply {
				taxVal := subtotal * tax.Rate
				itemTaxAmount += taxVal
				itemTaxSnapshots = append(itemTaxSnapshots, map[string]interface{}{
					"id": tax.ID.String(),
					"name": tax.Name,
					"rate": tax.Rate,
					"amount": taxVal,
				})
			}
		}
		
		snapBytes, _ := json.Marshal(itemTaxSnapshots)
		if len(itemTaxSnapshots) == 0 {
			snapBytes = []byte("[]")
		}

		orderItems = append(orderItems, entity.OrderItem{
			ProductID:    prod.ID.String(),
			ProductName:  prod.Name,
			ProductPrice: prod.Price,
			Size:         size,
			Quantity:     cItem.Quantity,
			Subtotal:     subtotal,
			TaxAmount:    itemTaxAmount,
			TaxSnapshot:  snapBytes,
		})
		
		// HIGH-V1: Midtrans works per item unit cost or line items.
		// We add each item and its tax as separate entries for Midtrans transparency.
		midtransItems = append(midtransItems, midtrans.ItemDetail{
			ID:    prod.ID.String(),
			Price: int64(math.Round(prod.Price)),
			Qty:   int32(cItem.Quantity),
			Name:  prod.Name,
		})
		
		if itemTaxAmount > 0 {
			midtransItems = append(midtransItems, midtrans.ItemDetail{
				ID:    "TAX_" + prod.ID.String()[:8],
				Price: int64(math.Round(itemTaxAmount)),
				Qty:   1, 
				Name:  "Tax - " + prod.Name[:min(20, len(prod.Name))],
			})
		}
		
		totalAmount += subtotal
		totalAmount += itemTaxAmount
	}

	// Calculate Packaging Weight: 100g base + (N-1)*50g extra
	if totalQty > 0 {
		totalWeight += 100 + (totalQty-1)*50
	}
	order.TotalWeight = totalWeight

	// Process Voucher Discount (BEFORE adding shipping)
	itemsTotal := 0.0
	for _, ci := range orderItems {
		itemsTotal += ci.Subtotal // the pure item cost
	}
	
	totalTaxForOrder := 0.0
	for _, ci := range orderItems {
		totalTaxForOrder += ci.TaxAmount
	}
	order.TotalTaxAmount = totalTaxForOrder
	
	var discountAmount float64
	var appliedVoucherCode *string

	if req.VoucherCode != "" {
		code := strings.ToUpper(strings.TrimSpace(req.VoucherCode))
		slog.Debug("[Checkout] Processing voucher", "original", req.VoucherCode, "normalized", code)
		
		valReq := &usecase.ValidateVoucherRequest{
			Code:      code,
			CartTotal: itemsTotal,
			Email:     session.Address.Email,
		}
		valRes, err := u.voucherUC.ValidateVoucher(ctx, finalUserID, valReq)
		if err != nil {
			// HIGH-V2: Passing through the actual validation message from VoucherUsecase 
			// (e.g. "Total belanja belum mencapai minimum") ensures user clarity.
			return nil, apperror.New(http.StatusBadRequest, "INVALID_VOUCHER", err.Error())
		}
		discountAmount = valRes.DiscountAmount
		code = valRes.Code
		appliedVoucherCode = &code

		// Cap discount so Midtrans gross_amount stays >= 1 IDR.
		// maxDiscount = itemsTotal + shippingCost - 1  (ensures at least 1 IDR is charged)
		maxAllowedDiscount := itemsTotal + shippingCostIDR - 1
		if maxAllowedDiscount < 0 {
			maxAllowedDiscount = 0
		}
		if discountAmount > maxAllowedDiscount {
			slog.Warn("[Checkout] Capping discount to prevent zero/negative Midtrans amount",
				"originalDiscount", discountAmount,
				"cappedTo", maxAllowedDiscount,
				"itemsTotal", itemsTotal,
				"shipping", shippingCostIDR)
			discountAmount = maxAllowedDiscount
		}

		midtransItems = append(midtransItems, midtrans.ItemDetail{
			ID:    "DISCOUNT",
			Price: -int64(math.Round(discountAmount)),
			Qty:   1,
			Name:  "Voucher Discount",
		})
		
		totalAmount -= discountAmount
	}

	// Midtrans Item for Shipping
	midtransItems = append(midtransItems, midtrans.ItemDetail{
		ID:    "SHIPPING",
		Price: int64(math.Round(shippingCostIDR)),
		Qty:   1,
		Name:  "Shipping Cost",
	})
	totalAmount += shippingCostIDR

	// 4. Create Order and Deduct Stock within a Transaction
	err = u.orderRepo.WithTx(ctx, func(txRepo repository.OrderRepository) error {
		tx := txRepo.GetDB()
		
		order.GrandTotal = totalAmount
		order.TotalAmount = itemsTotal
		order.DiscountAmount = discountAmount
		order.VoucherCode = appliedVoucherCode
		order.Items = orderItems

		// Deduct Stock (Pessimistic Reservation)
		for _, item := range order.Items {
			p, err := u.productRepo.GetByIDForUpdate(ctx, tx, item.ProductID)
			if err != nil {
				return err
			}

			if err := p.DeductStock(item.Size, item.Quantity); err != nil {
				return err // Will trigger rollback
			}

			if p.Stock <= 0 {
				p.IsActive = false
			}

			if err := tx.Save(p).Error; err != nil {
				return err
			}
		}

		// Save Order
		if err := txRepo.Create(ctx, order); err != nil {
			return err
		}

		// Save Order Status History
		history := &entity.OrderStatusHistory{
			OrderID:     order.ID,
			Status:      entity.OrderStatusPending,
			Description: "Order created, stock reserved, waiting for payment",
		}
		if err := txRepo.CreateHistory(ctx, history); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		u.redis.Del(ctx, idemKey)
		if strings.Contains(err.Error(), "insufficient stock") {
			return nil, apperror.ErrInsufficientStock
		}
		return nil, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to process checkout transaction: "+err.Error(), err)
	}

	// Apply voucher formally to record usage now that order is successfully created
	if appliedVoucherCode != nil {
		applyReq := &usecase.ApplyVoucherRequest{
			Code:      *appliedVoucherCode,
			OrderID:   order.ID, // int64 — matches orders.id BIGINT and voucher_usages.order_id BIGINT
			CartTotal: itemsTotal,
		}
		_, applyErr := u.voucherUC.ApplyVoucher(ctx, finalUserID, applyReq)
		if applyErr != nil {
			slog.Error("Failed to apply voucher to order, usage not recorded", "order", order.ID, "voucher", *appliedVoucherCode, "err", applyErr)
			// We choose to continue because order is already created and transaction is committed.
			// Admin might need to manually reconcile if this happens (rare).
		}
	}

	// 4. Charge Midtrans using direct IDR amounts
	var totalGrossIDR int64
	for _, item := range midtransItems {
		totalGrossIDR += item.Price * int64(item.Qty)
		slog.Info("[Checkout] Midtrans Item Detail", 
			"id", item.ID, 
			"name", item.Name, 
			"price", item.Price, 
			"qty", item.Qty,
			"subtotal", item.Price * int64(item.Qty))
	}

	slog.Info("[Checkout] Final Midtrans Charge Calculation", 
		"orderID", order.OrderNumber, 
		"totalGrossIDR", totalGrossIDR, 
		"discountAmount", discountAmount)

	// Guard clause: Midtrans requires gross_amount between 0.01 and 999999999.00
	if totalGrossIDR <= 0 || totalGrossIDR >= 1000000000 {
		u.redis.Del(ctx, idemKey)
		slog.Error("[Checkout] totalGrossIDR is out of range, cannot charge Midtrans",
			"totalGrossIDR", totalGrossIDR, "orderID", order.OrderNumber)
		return nil, apperror.New(http.StatusUnprocessableEntity, "INVALID_AMOUNT",
			"total payment amount must be between 1 and 999,999,999 IDR")
	}

	// Build expiry based on payment method:
	// - credit_card: 30 min (3DS flow may take time)
	// - qris: 15 min (standard QRIS expiry per ASPI regulation)
	// - bank_transfer: 60 min (user needs time to transfer)
	expiryDuration := 30
	expiryUnit := "minute"
	switch req.PaymentMethod {
	case "qris", "gopay":
		expiryDuration = 15
	case "bank_transfer", "echannel":
		expiryDuration = 60
	}

	// Build customer name from session (split by first space)
	customerFName := session.Address.RecipientName
	customerLName := ""
	if idx := strings.Index(session.Address.RecipientName, " "); idx > 0 {
		customerFName = session.Address.RecipientName[:idx]
		customerLName = session.Address.RecipientName[idx+1:]
	}

	chargeReq := &midtrans.ChargeRequest{
		OrderID:           order.OrderNumber,
		GrossAmount:       totalGrossIDR,
		PaymentType:       req.PaymentMethod,
		CreditCardTokenID: req.CreditCardTokenID,
		BankTransfer:      req.BankTransfer,
		ItemDetails:       midtransItems,
		ExpiryDuration:    expiryDuration,
		ExpiryUnit:        expiryUnit,
		// CustomerDetail is mandatory in Production for fraud detection
		CustomerDetail: &midtrans.CustomerDetail{
			FName: customerFName,
			LName: customerLName,
			Email: session.Address.Email,
			Phone: session.Address.Phone,
		},
	}

	chargeRes, err := u.paymentGW.CreateCharge(ctx, chargeReq)
	if err != nil {
		// CRIT-V2-04: Do NOT delete idemKey here — the order is already committed to the DB.
		// If we delete the key, the user can retry and create a DUPLICATE order (double stock deduction).
		// Instead, keep the key alive so re-submissions are blocked, and return the order info
		// so the client can retry payment on the SAME order via a dedicated retry endpoint.
		slog.Error("[Checkout] Midtrans charge FAILED — order committed but payment not initialized. "+
			"Idempotency key preserved to prevent duplicate orders.",
			"order_number", order.OrderNumber,
			"order_id", order.ID,
			"payment_method", req.PaymentMethod,
			"gross_amount", totalGrossIDR,
			"is_production", u.cfg.MidtransIsProduction,
			"error", err.Error(),
		)
		// Return the raw Midtrans error message so it's visible in frontend toast
		return nil, apperror.Wrap(http.StatusBadGateway, "PAYMENT_GATEWAY_ERROR", err.Error(), err)
	}

	// 5. Extract payment URL
	result := &usecase.PaymentResult{
		OrderID:     order.ID,
		OrderNumber: order.OrderNumber,
		Status:      chargeRes.TransactionStatus,
	}

	if chargeRes.RedirectURL != "" {
		result.PaymentURL = chargeRes.RedirectURL
	}
	if len(chargeRes.Actions) > 0 {
		for _, action := range chargeRes.Actions {
			switch action.Name {
			// QRIS image — Production and Sandbox may use different names
			case "generate-qr-code", "qr-code", "show-payment-code", "gopay-qr", "qr-display":
				result.QRISImageURL = action.URL
			// Deeplink for GoPay / e-wallet
			case "deeplink-redirect", "app-link":
				result.PaymentURL = action.URL
			// 3DS redirect for credit card
			case "redirect":
				if result.PaymentURL == "" {
					result.PaymentURL = action.URL
				}
			}
		}
	}

	// For QRIS/GoPay, if we only have a payment URL but no explicit Image URL, 
	// use it as Image URL so it displays nicely in our Success Screen instead of a redirect.
	if (req.PaymentMethod == "qris" || req.PaymentMethod == "gopay") && result.QRISImageURL == "" && result.PaymentURL != "" {
		result.QRISImageURL = result.PaymentURL
	}

	// Fallback: also try QRString field directly (some Production responses use this)
	if result.QRISImageURL == "" && chargeRes.QRString != "" {
		// QRString contains raw QR data, not an image URL.
		// Generate a QR image URL via a public API as fallback.
		result.QRISImageURL = "https://api.qrserver.com/v1/create-qr-code/?size=300x300&data=" + chargeRes.QRString
	}

	// 6. Update order with Midtrans info
	// CRIT-04: Do NOT silence this error — if this fails, the order has no payment metadata,
	// causing reconciliation issues when the webhook arrives.
	if updateErr := u.orderRepo.UpdateStatus(ctx, order.ID, repository.UpdateOrderStatusParam{
		Status:              entity.OrderStatusPending,
		PaymentMethod:       req.PaymentMethod,
		MidtransPaymentType: string(chargeRes.PaymentType),
		MidtransURL:         result.PaymentURL,
	}); updateErr != nil {
		slog.Error("CRITICAL: Failed to update order metadata after Midtrans charge — manual reconciliation may be needed",
			"order_id", order.ID,
			"order_number", order.OrderNumber,
			"payment_method", req.PaymentMethod,
			"error", updateErr.Error(),
		)
	}

	// 7. Cleanup: Delete local Redis session (Keep cart until payment success)
	// Deleting the session key immediately drops the lock on the cart
	// But since we want to prevent editing WHILE payment is pending at Midtrans,
	// we keep it deleted here and handle the unlock (DeleteSession) in webhook on failure.
	_ = u.redis.Del(ctx, redisKey(sessionID))

	return result, nil
}

// ─── GetSession ─────────────────────────────────────────────────────────────

func (u *checkoutUsecase) GetSession(ctx context.Context, sessionID string) (*usecase.CheckoutSession, error) {
	session, err := u.loadSession(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	// Return nil without error if not found (so handler can return 200 with null)
	return session, nil
}

// ─── DeleteSession ──────────────────────────────────────────────────────────

func (u *checkoutUsecase) DeleteSession(ctx context.Context, sessionID string) error {
	// Deleting the session key immediately drops the lock on the cart
	key := redisKey(sessionID)
	err := u.redis.Del(ctx, key).Err()
	if err != nil {
		return apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to clear checkout session", err)
	}
	return nil
}

// ─── GetOrderStatus ──────────────────────────────────────────────────────────

// GetOrderStatus is a lightweight read that allows the frontend to poll
// payment completion without requiring full JWT auth.
func (u *checkoutUsecase) GetOrderStatus(ctx context.Context, orderNumber string, sessionID string) (string, error) {
	order, err := u.orderRepo.FindByOrderNumber(ctx, orderNumber)
	if err != nil {
		return "", apperror.Wrap(http.StatusNotFound, "ORDER_NOT_FOUND", "order not found", err)
	}
	// HIGH-V2-06: Prevent timing side-channel by doing the exact same work 
	// (session parsing & ownership comparison) even if order is not found.
	var dummyCartSession string
	var dummyUserID int64
	
	if order != nil {
		dummyCartSession = order.CartSessionID
		dummyUserID = order.UserID
	}
	
	isOwner := false
	if strings.HasPrefix(sessionID, "guest_") {
		// Use ConstantTimeCompare to prevent timing attacks on session ID
		if subtle.ConstantTimeCompare([]byte(dummyCartSession), []byte(sessionID)) == 1 {
			isOwner = true
		}
	} else {
		userID, parseErr := strconv.ParseInt(sessionID, 10, 64)
		if parseErr == nil && dummyUserID == userID {
			isOwner = true
		}
	}

	if err != nil || order == nil || !isOwner {
		// Return exactly the same error to the client whether order exists or not
		return "", apperror.Wrap(http.StatusNotFound, "ORDER_NOT_FOUND", "order not found", err)
	}

	// Map internal domain statuses back to what the legacy frontend expects
	status := order.Status
	if status == entity.OrderStatusOrder || status == entity.OrderStatusPacking || status == entity.OrderStatusDelivery || status == entity.OrderStatusDone {
		status = "PAID" // The frontend reacts to PAID to show success animations
	}

	return status, nil
}
func (u *checkoutUsecase) ValidateStock(ctx context.Context, sessionID string) (*usecase.StockValidationResponse, error) {
	// Fetch cart items
	cartItems, err := u.cartRepo.GetItems(ctx, sessionID)
	if err != nil {
		return nil, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch cart", err)
	}

	result := &usecase.StockValidationResponse{
		Valid: true,
		Items: []usecase.StockValidationItem{},
	}

	if len(cartItems) == 0 {
		return result, nil
	}

	// HIGH-V2-01: Batch fetch products to avoid N+1 queries.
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

	for _, cItem := range cartItems {
		cleanID := strings.Split(cItem.ProductID, ":")[0]
		size := ""
		if parts := strings.Split(cItem.ProductID, ":"); len(parts) > 1 {
			size = parts[1]
		}

		prod, ok := productMap[cleanID]
		if !ok || prod == nil {
			result.Valid = false
			result.Items = append(result.Items, usecase.StockValidationItem{
				ProductID:    cItem.ProductID,
				ProductName:  "Unknown Product",
				Requested:    cItem.Quantity,
				Available:    0,
				IsSufficient: false,
			})
			continue
		}

		available := prod.Stock
		if size != "" && len(prod.Attributes) > 0 {
			var attrs struct {
				Sizes []struct {
					Name  string `json:"name"`
					Stock int    `json:"stock"`
				} `json:"sizes"`
			}
			if err := json.Unmarshal(prod.Attributes, &attrs); err == nil && len(attrs.Sizes) > 0 {
				for _, s := range attrs.Sizes {
					if strings.EqualFold(s.Name, size) {
						available = s.Stock
						break
					}
				}
			}
		}

		isSufficient := available >= cItem.Quantity
		if !isSufficient {
			result.Valid = false
		}

		result.Items = append(result.Items, usecase.StockValidationItem{
			ProductID:    prod.ID.String(),
			ProductName:  prod.Name,
			Size:         size,
			Requested:    cItem.Quantity,
			Available:    available,
			IsSufficient: isSufficient,
		})
	}

	return result, nil
}

