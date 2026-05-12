package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"zaza/internal/config"
	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	"zaza/internal/domain/usecase"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/logistics"
	"zaza/internal/pkg/pdf"
	"zaza/internal/pkg/s3"

	"github.com/google/uuid"
)

type logisticWorkflowUsecase struct {
	orderRepo   repository.OrderRepository
	authRepo    repository.AuthRepository
	logisticsGW logistics.Gateway
	s3Client    *s3.Client
	notifUC     usecase.NotificationUsecase
	cfg         *config.Config
}

// NewLogisticWorkflowUsecase creates this usecase with all required dependencies.
func NewLogisticWorkflowUsecase(
	orderRepo repository.OrderRepository,
	authRepo repository.AuthRepository,
	logisticsGW logistics.Gateway,
	s3Client *s3.Client,
	notifUC usecase.NotificationUsecase,
	cfg *config.Config,
) usecase.LogisticWorkflowUsecase {
	return &logisticWorkflowUsecase{
		orderRepo:   orderRepo,
		authRepo:    authRepo,
		logisticsGW: logisticsGW,
		s3Client:    s3Client,
		notifUC:     notifUC,
		cfg:         cfg,
	}
}

// VerifyAndLock does the "Verifikasi & Buat Resi" flow:
// 1. Generate Biteship waybill (reuses AllocateBiteshipOrder logic)
// 2. Lock order (is_locked = true, no cancel/refund after this)
// 3. Assign picking staff
// 4. Set status → PICKING
func (u *logisticWorkflowUsecase) BulkVerifyAndLock(ctx context.Context, staffID int64, orderIDs []int64, pickingStaffID int64, toteID string) error {
	for _, id := range orderIDs {
		_, err := u.VerifyAndLock(ctx, staffID, id, pickingStaffID, toteID)
		if err != nil {
			slog.Error("BulkVerifyAndLock: failed for order", "order_id", id, "error", err)
		}
	}
	return nil
}

func (u *logisticWorkflowUsecase) VerifyAndLock(ctx context.Context, staffID, orderID int64, pickingStaffID int64, toteID string) (*entity.Order, error) {
	order, err := u.orderRepo.FindByID(ctx, orderID)
	if err != nil || order == nil {
		return nil, apperror.New(http.StatusNotFound, "NOT_FOUND", "order not found")
	}

	// Only allow verified/paid orders
	if order.Status != entity.OrderStatusOrder && order.Status != "PAID" {
		return nil, apperror.New(http.StatusUnprocessableEntity, "INVALID_STATUS",
			fmt.Sprintf("order must be in ORDER/PAID status, currently: %s", order.Status))
	}

	if order.IsLocked {
		return nil, apperror.New(http.StatusConflict, "ALREADY_LOCKED", "order already verified and locked")
	}

	// Auto-assignment if pickingStaffID is 0
	if pickingStaffID == 0 {
		bestID, err := u.FindBestStaffForPicking(ctx)
		if err != nil {
			slog.Warn("VerifyAndLock: auto-assignment failed, no eligible staff found", "order_id", orderID)
			// We can still lock it but leave picking_staff_id as NULL for later assignment
		} else {
			pickingStaffID = bestID
		}
	}

	// Generate Biteship waybill if not already allocated
	if order.BiteshipOrderID == "" {
		slog.Info("VerifyAndLock: allocating Biteship order", "order_id", orderID)
		// Simplified allocation — reuse existing logistics gateway
		req := u.buildBiteshipRequest(order)
		res, err := u.logisticsGW.CreateOrder(ctx, req)
		if err != nil {
			return nil, apperror.Wrap(http.StatusBadGateway, "LOGISTICS_ERROR", "failed to generate shipping label via Biteship", err)
		}

		order.BiteshipOrderID = res.BiteshipOrderID
		order.TrackingID = res.TrackingID
		order.WaybillID = res.WaybillID
	}

	// Lock and update order
	now := time.Now()
	db := u.orderRepo.GetDB()
	updates := map[string]interface{}{
		"status":                    entity.OrderStatusPicking,
		"is_locked":                 true,
		"is_shipping_label_created": true,
		"picking_staff_id":          nil, // Handle assignment below
		"tote_id":                   toteID,
		"verified_at":               now,
		"verified_by":               staffID,
		"assigned_at":               now,
		"assignment_expires_at":     now.Add(15 * time.Second),
		"biteship_order_id":         order.BiteshipOrderID,
		"tracking_id":               order.TrackingID,
		"waybill_id":                order.WaybillID,
		"updated_at":                now,
	}

	if pickingStaffID > 0 {
		updates["picking_staff_id"] = pickingStaffID
	}

	if err := db.Model(&entity.Order{}).Where("id = ?", order.ID).Updates(updates).Error; err != nil {
		return nil, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to lock and update order", err)
	}

	// Record history
	_ = u.orderRepo.CreateHistory(ctx, &entity.OrderStatusHistory{
		OrderID:     orderID,
		Status:      entity.OrderStatusPicking,
		Description: fmt.Sprintf("Order verified, locked, and assigned to warehouse staff (ID: %d) by admin (ID: %d)", pickingStaffID, staffID),
		ActorID:     &staffID,
	})

	// Trigger "PACKING" notification (customer-friendly) for PICKING status
	_ = u.notifUC.NotifyOrderStatus(ctx, order.UserID, order.ID, entity.StatusPacking, order.WaybillID)

	// Return refreshed order
	return u.orderRepo.FindByID(ctx, orderID)
}

func (u *logisticWorkflowUsecase) GetPickingList(ctx context.Context, orderID int64) (*entity.Order, error) {
	return u.orderRepo.FindByID(ctx, orderID)
}

func (u *logisticWorkflowUsecase) GenerateBulkPickingListPDF(ctx context.Context, orderIDs []int64) ([]byte, error) {
	var orders []entity.Order
	for _, id := range orderIDs {
		order, err := u.orderRepo.FindByID(ctx, id)
		if err == nil && order != nil {
			orders = append(orders, *order)
		}
	}

	if len(orders) == 0 {
		return nil, apperror.New(http.StatusBadRequest, "BAD_REQUEST", "no valid orders found for picking list")
	}

	return pdf.GenerateBulkPickingListPDF(orders)
}

func (u *logisticWorkflowUsecase) GeneratePickingListPDF(ctx context.Context, orderID int64) ([]byte, error) {
	order, err := u.orderRepo.FindByID(ctx, orderID)
	if err != nil || order == nil {
		return nil, apperror.New(http.StatusNotFound, "NOT_FOUND", "order not found")
	}

	staffName := "Unassigned"
	if order.PickingStaffUser != nil {
		staffName = order.PickingStaffUser.Name
	} else if order.PickingStaffID != nil {
		staffName = fmt.Sprintf("Staff #%d", *order.PickingStaffID)
	}

	return pdf.GeneratePickingListPDF(order, staffName)
}

// ---- Evidence (Shared) ----

func (u *logisticWorkflowUsecase) GeneratePresignedURL(ctx context.Context, orderID int64, stage, filename, contentType string) (string, string, error) {
	// Validate stage
	validStages := map[string]bool{
		entity.EvidenceStageGudang:   true,
		entity.EvidenceStagePacking:  true,
		entity.EvidenceStageDelivery: true,
	}
	if !validStages[stage] {
		return "", "", apperror.New(http.StatusBadRequest, "INVALID_STAGE", "stage must be gudang, packing, or delivery")
	}

	ext := strings.ToLower(filepath.Ext(filename))
	objectKey := fmt.Sprintf("evidence/%d/%s/%s%s", orderID, stage, uuid.New().String(), ext)

	presigned, publicURL, err := u.s3Client.GeneratePresignedPutURL(objectKey, contentType, 0, 15*time.Minute)
	if err != nil {
		return "", "", apperror.Wrap(http.StatusInternalServerError, "S3_ERROR", "failed to generate presigned URL", err)
	}

	return presigned, publicURL, nil
}

func (u *logisticWorkflowUsecase) SaveEvidence(ctx context.Context, staffID, orderID int64, stage, imageURL, note string) error {
	evidence := &entity.OrderEvidence{
		OrderID:  orderID,
		Stage:    stage,
		ImageURL: imageURL,
		UploadBy: staffID,
		Note:     note,
	}

	db := u.orderRepo.GetDB()
	if err := db.Create(evidence).Error; err != nil {
		return err
	}

	// Performance Tracking: Set packing_started_at on first evidence upload in packing stage
	if stage == entity.EvidenceStagePacking {
		db.Model(&entity.Order{}).Where("id = ? AND packing_started_at IS NULL", orderID).Updates(map[string]interface{}{
			"packing_started_at": time.Now(),
			"packing_started_by": staffID,
		})
	}

	return nil
}

func (u *logisticWorkflowUsecase) GetEvidences(ctx context.Context, orderID int64, stage string) ([]entity.OrderEvidence, error) {
	var evidences []entity.OrderEvidence
	db := u.orderRepo.GetDB()
	q := db.Where("order_id = ?", orderID)
	if stage != "" {
		q = q.Where("stage = ?", stage)
	}
	if err := q.Order("created_at ASC").Find(&evidences).Error; err != nil {
		return nil, err
	}
	return evidences, nil
}

// ---- Gudang ----

func (u *logisticWorkflowUsecase) GetGudangOrders(ctx context.Context, staffID int64, limit, offset int) ([]entity.Order, int64, error) {
	db := u.orderRepo.GetDB()
	var orders []entity.Order
	var total int64

	// Show orders assigned to me OR orders that are NOT YET assigned to anyone
	q := db.Model(&entity.Order{}).Where("status = ? AND (picking_staff_id = ? OR picking_staff_id IS NULL)", entity.OrderStatusPicking, staffID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if limit <= 0 {
		limit = 50
	}
	if err := q.Preload("Items").Preload("Address").Preload("User").
		Preload("PickingStaffUser").Preload("PickingStartedByUser").
		Preload("PackingStartedByUser").Preload("PackedByUser").Preload("DispatchedByUser").
		Order("created_at ASC").Limit(limit).Offset(offset).Find(&orders).Error; err != nil {
		return nil, 0, err
	}
	return orders, total, nil
}

func (u *logisticWorkflowUsecase) AcceptTask(ctx context.Context, staffID, orderID int64, toteID string) error {
	db := u.orderRepo.GetDB()
	var order entity.Order
	if err := db.Where("id = ? AND (picking_staff_id = ? OR picking_staff_id IS NULL)", orderID, staffID).First(&order).Error; err != nil {
		return apperror.New(http.StatusNotFound, "NOT_FOUND", "order not found or taken by someone else")
	}

	if order.Status != entity.OrderStatusPicking {
		return apperror.New(http.StatusUnprocessableEntity, "INVALID_STATUS", "order is not in PICKING status")
	}

	now := time.Now()
	updates := map[string]interface{}{
		"picking_staff_id":   staffID,
		"tote_id":            toteID,
		"picking_started_at": now,
		"updated_at":         now,
	}

	if err := db.Model(&entity.Order{}).Where("id = ?", orderID).Updates(updates).Error; err != nil {
		return err
	}

	_ = u.orderRepo.CreateHistory(ctx, &entity.OrderStatusHistory{
		OrderID:     orderID,
		Status:      entity.OrderStatusPicking,
		Description: fmt.Sprintf("Task accepted and bin linked (Tote: %s) by staff (ID: %d)", toteID, staffID),
		ActorID:     &staffID,
	})

	return nil
}

func (u *logisticWorkflowUsecase) PickItem(ctx context.Context, staffID, orderID, itemID int64) error {
	db := u.orderRepo.GetDB()

	// Verify order belongs to this staff OR is unassigned (claiming it)
	var order entity.Order
	if err := db.Where("id = ? AND (picking_staff_id = ? OR picking_staff_id IS NULL)", orderID, staffID).First(&order).Error; err != nil {
		return apperror.New(http.StatusNotFound, "NOT_FOUND", "order not found or taken by someone else")
	}

	// If unassigned, claim it
	if order.PickingStaffID == nil {
		db.Model(&entity.Order{}).Where("id = ?", orderID).Update("picking_staff_id", staffID)
	}

	if order.Status != entity.OrderStatusPicking {
		return apperror.New(http.StatusUnprocessableEntity, "INVALID_STATUS", "order is not in PICKING status")
	}

	result := db.Model(&entity.OrderItem{}).Where("id = ? AND order_id = ?", itemID, orderID).Update("is_picked", true)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperror.New(http.StatusNotFound, "NOT_FOUND", "item not found in this order")
	}

	// Set picking_started_at if this is the first item being picked
	if order.PickingStartedAt == nil {
		db.Model(&entity.Order{}).Where("id = ?", orderID).Updates(map[string]interface{}{
			"picking_started_at": time.Now(),
			"picking_started_by": staffID,
		})
	}

	return nil
}

func (u *logisticWorkflowUsecase) HandoverToPacking(ctx context.Context, staffID, orderID int64) error {
	db := u.orderRepo.GetDB()

	var order entity.Order
	if err := db.Preload("Items").Where("id = ? AND picking_staff_id = ?", orderID, staffID).First(&order).Error; err != nil {
		return apperror.New(http.StatusNotFound, "NOT_FOUND", "order not found or not assigned to you")
	}

	if order.Status != entity.OrderStatusPicking {
		return apperror.New(http.StatusUnprocessableEntity, "INVALID_STATUS", "order is not in PICKING status")
	}

	// Validate all items are picked
	for _, item := range order.Items {
		if !item.IsPicked {
			return apperror.New(http.StatusUnprocessableEntity, "ITEMS_NOT_PICKED",
				fmt.Sprintf("item '%s' belum dicentang", item.ProductName))
		}
	}

	// Validate minimum 1 photo evidence
	var evidenceCount int64
	db.Model(&entity.OrderEvidence{}).Where("order_id = ? AND stage = ?", orderID, entity.EvidenceStageGudang).Count(&evidenceCount)
	if evidenceCount == 0 {
		return apperror.New(http.StatusUnprocessableEntity, "NO_EVIDENCE", "upload minimal 1 foto kondisi barang sebelum serah terima")
	}

	// Transition
	now := time.Now()
	if err := db.Model(&entity.Order{}).Where("id = ?", orderID).Updates(map[string]interface{}{
		"status":     entity.OrderStatusReadyToPack,
		"updated_at": now,
	}).Error; err != nil {
		return apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update status", err)
	}

	_ = u.orderRepo.CreateHistory(ctx, &entity.OrderStatusHistory{
		OrderID:     orderID,
		Status:      entity.OrderStatusReadyToPack,
		Description: fmt.Sprintf("Barang diserahkan ke tim packing oleh gudang staff (ID: %d)", staffID),
		ActorID:     &staffID,
	})

	// Trigger "PACKING" notification
	_ = u.notifUC.NotifyOrderStatus(ctx, order.UserID, order.ID, entity.StatusPacking, order.WaybillID)

	return nil
}

// ---- Packing ----

func (u *logisticWorkflowUsecase) GetPackingOrders(ctx context.Context, limit, offset int) ([]entity.Order, int64, error) {
	db := u.orderRepo.GetDB()
	var orders []entity.Order
	var total int64

	q := db.Model(&entity.Order{}).Where("status = ?", entity.OrderStatusReadyToPack)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if limit <= 0 {
		limit = 50
	}
	if err := q.Preload("Items").Preload("Address").Preload("User").
		Preload("PickingStaffUser").Preload("PickingStartedByUser").
		Preload("PackingStartedByUser").Preload("PackedByUser").Preload("DispatchedByUser").
		Order("created_at ASC").Limit(limit).Offset(offset).Find(&orders).Error; err != nil {
		return nil, 0, err
	}
	return orders, total, nil
}

func (u *logisticWorkflowUsecase) CompletePacking(ctx context.Context, staffID, orderID int64) error {
	db := u.orderRepo.GetDB()

	var order entity.Order
	if err := db.Where("id = ? AND status = ?", orderID, entity.OrderStatusReadyToPack).First(&order).Error; err != nil {
		return apperror.New(http.StatusNotFound, "NOT_FOUND", "order not found or not in READY_TO_PACK status")
	}

	// Validate minimum 2 packing photos
	var evidenceCount int64
	db.Model(&entity.OrderEvidence{}).Where("order_id = ? AND stage = ?", orderID, entity.EvidenceStagePacking).Count(&evidenceCount)
	if evidenceCount < 2 {
		return apperror.New(http.StatusUnprocessableEntity, "INSUFFICIENT_EVIDENCE",
			fmt.Sprintf("upload minimal 2 foto bukti packing (saat ini: %d)", evidenceCount))
	}

	now := time.Now()
	if err := db.Model(&entity.Order{}).Where("id = ?", orderID).Updates(map[string]interface{}{
		"status":     entity.OrderStatusReadyForPickup,
		"packed_by":  staffID,
		"packed_at":  now,
		"updated_at": now,
	}).Error; err != nil {
		return apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update status", err)
	}

	_ = u.orderRepo.CreateHistory(ctx, &entity.OrderStatusHistory{
		OrderID:     orderID,
		Status:      entity.OrderStatusReadyForPickup,
		Description: fmt.Sprintf("Packing selesai oleh staff (ID: %d)", staffID),
		ActorID:     &staffID,
	})

	return nil
}

// ---- Delivery ----

func (u *logisticWorkflowUsecase) GetDeliveryOrders(ctx context.Context, limit, offset int) ([]entity.Order, int64, error) {
	db := u.orderRepo.GetDB()
	var orders []entity.Order
	var total int64

	q := db.Model(&entity.Order{}).Where("status = ?", entity.OrderStatusReadyForPickup)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if limit <= 0 {
		limit = 50
	}
	if err := q.Preload("Items").Preload("Address").Preload("User").
		Preload("PickingStaffUser").Preload("PickingStartedByUser").
		Preload("PackingStartedByUser").Preload("PackedByUser").Preload("DispatchedByUser").
		Order("courier_company ASC, created_at ASC").Limit(limit).Offset(offset).Find(&orders).Error; err != nil {
		return nil, 0, err
	}
	return orders, total, nil
}

func (u *logisticWorkflowUsecase) DispatchOrder(ctx context.Context, staffID, orderID int64) error {
	db := u.orderRepo.GetDB()

	var order entity.Order
	if err := db.Where("id = ? AND status = ?", orderID, entity.OrderStatusReadyForPickup).First(&order).Error; err != nil {
		return apperror.New(http.StatusNotFound, "NOT_FOUND", "order not found or not in READY_FOR_PICKUP status")
	}

	// Validate delivery evidence
	var evidenceCount int64
	db.Model(&entity.OrderEvidence{}).Where("order_id = ? AND stage = ?", orderID, entity.EvidenceStageDelivery).Count(&evidenceCount)
	if evidenceCount == 0 {
		return apperror.New(http.StatusUnprocessableEntity, "NO_EVIDENCE", "upload bukti serah terima ke ekspedisi sebelum dispatch")
	}

	now := time.Now()
	if err := db.Model(&entity.Order{}).Where("id = ?", orderID).Updates(map[string]interface{}{
		"status":        entity.OrderStatusDelivery,
		"dispatched_by": staffID,
		"dispatched_at": now,
		"updated_at":    now,
	}).Error; err != nil {
		return apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update status", err)
	}

	_ = u.orderRepo.CreateHistory(ctx, &entity.OrderStatusHistory{
		OrderID:     orderID,
		Status:      entity.OrderStatusDelivery,
		Description: fmt.Sprintf("Order diserahkan ke ekspedisi oleh staff (ID: %d)", staffID),
		ActorID:     &staffID,
	})

	// Trigger "DELIVERY" notification and websocket
	_ = u.notifUC.NotifyOrderStatus(ctx, order.UserID, order.ID, entity.StatusDelivery, order.WaybillID)

	return nil
}

// ---- Staff Listing ----

func (u *logisticWorkflowUsecase) ListStaff(ctx context.Context) ([]entity.User, error) {
	db := u.orderRepo.GetDB()
	var users []entity.User
	// Get all staff and admin users for assignment
	if err := db.Where("role IN (?, ?) AND is_active = true", "staff", "admin").
		Select("id, name, email, role, last_active_at").
		Order("name ASC").
		Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

func (u *logisticWorkflowUsecase) UpdateHeartbeat(ctx context.Context, staffID int64) error {
	now := time.Now()
	// Using GORM update to set last_active_at
	return u.orderRepo.GetDB().Model(&entity.User{}).Where("id = ?", staffID).Update("last_active_at", now).Error
}

// FindBestStaffForPicking finds the best available picking staff based on:
// 1. Presence (last_active_at >= 2 minutes ago)
// 2. Workload (orders with Status=PICKING)
// 3. Max capacity (active orders < 4)
func (u *logisticWorkflowUsecase) FindBestStaffForPicking(ctx context.Context) (int64, error) {
	db := u.orderRepo.GetDB()
	var result struct {
		ID int64
	}

	// Only consider staff active within the last 2 minutes
	twoMinutesAgo := time.Now().Add(-2 * time.Minute)

	err := db.Raw(`
		SELECT u.id
		FROM users u
		LEFT JOIN orders o ON u.id = o.picking_staff_id AND o.status = 'PICKING'
		WHERE u.role IN ('staff', 'admin') 
		  AND u.is_active = true 
		  AND u.last_active_at >= ?
		GROUP BY u.id
		HAVING COUNT(o.id) < 4
		ORDER BY COUNT(o.id) ASC, u.id ASC
		LIMIT 1
	`, twoMinutesAgo).Scan(&result).Error

	if err != nil {
		return 0, err
	}

	if result.ID == 0 {
		return 0, apperror.New(http.StatusNotFound, "STAFF_NOT_AVAILABLE", "no active staff available under the 4-order limit")
	}

	return result.ID, nil
}

func (u *logisticWorkflowUsecase) AutoReassignStaleOrders(ctx context.Context) error {
	db := u.orderRepo.GetDB()
	var orders []entity.Order

	// Find orders that are:
	// 1. Status 'PICKING'
	// 2. Not started picking yet (picking_started_at IS NULL)
	// 3. Assigned to someone
	// 4. Deadline expired (15s elapsed)
	// Find orders that are:
	// 1. Status 'PICKING'
	// 2. Not started picking yet (picking_started_at IS NULL)
	// 3. EITHER assigned to someone and expired OR NOT ASSIGNED TO ANYONE YET
	err := db.Where("status = ? AND picking_started_at IS NULL AND ( (picking_staff_id IS NOT NULL AND assignment_expires_at < ?) OR (picking_staff_id IS NULL) )", 
		entity.OrderStatusPicking, time.Now()).Find(&orders).Error
	if err != nil {
		return err
	}

	for _, order := range orders {
		slog.Info("AutoReassignStaleOrders: task expired, reassigning", "order_id", order.ID, "previous_staff", order.PickingStaffID)
		
		// Attempt to find new staff (must be someone else or someone who is now available)
		newStaff, err := u.FindBestStaffForPicking(ctx)
		if err != nil {
			slog.Warn("AutoReassignStaleOrders: no new staff found, clearing current assignment to queue", "order_id", order.ID)
			db.Model(&entity.Order{}).Where("id = ?", order.ID).Updates(map[string]interface{}{
				"picking_staff_id": nil,
				"assigned_at": nil,
				"assignment_expires_at": nil,
			})
			continue
		}

		// Reassign to the best candidate found
		now := time.Now()
		db.Model(&entity.Order{}).Where("id = ?", order.ID).Updates(map[string]interface{}{
			"picking_staff_id": newStaff,
			"assigned_at": now,
			"assignment_expires_at": now.Add(15 * time.Second),
		})

		// Log history
		_ = u.orderRepo.CreateHistory(ctx, &entity.OrderStatusHistory{
			OrderID:     order.ID,
			Status:      entity.OrderStatusPicking,
			Description: fmt.Sprintf("Auto-Reassigned to staff ID: %d due to inactivity timeout (15s)", newStaff),
			Action:      "AUTO_REASSIGN",
		})
	}
	return nil
}

// ---- Helper ----

func (u *logisticWorkflowUsecase) buildBiteshipRequest(order *entity.Order) logistics.CreateOrderRequest {
	destName := "Customer"
	destEmail := "customer@zaza.com"
	if order.User != nil {
		if order.User.Name != "" {
			destName = order.User.Name
		}
		if order.User.Email != "" {
			destEmail = order.User.Email
		}
	}

	courierCompany := strings.ToLower(order.CourierCompany)
	courierType := strings.ToLower(order.CourierType)
	if courierCompany == "" {
		courierCompany = "jne"
	}
	if courierType == "" {
		courierType = "reg"
	}

	destPhone := ""
	destAddress := ""
	destPostal := ""
	destAreaID := ""
	var destLat, destLng *float64

	if order.Address != nil {
		destPhone = order.Address.Phone
		destAddress = order.Address.AddressLine1 + " " + order.Address.AddressLine2
		destPostal = order.Address.PostalCode
		destAreaID = order.Address.AreaID
		destLat = order.Address.Latitude
		destLng = order.Address.Longitude
	}

	req := logistics.CreateOrderRequest{
		ShipperName:    "ZAZA Store",
		ShipperPhone:   "08123456789",
		ShipperEmail:   "store@zaza.com",
		OriginAddress:  "ZAZA Store Official, Jakarta Selatan",
		OriginPostal:   u.cfg.WarehousePostalCode,
		DestName:       destName,
		DestPhone:      destPhone,
		DestEmail:      destEmail,
		DestAddress:    destAddress,
		DestPostal:     destPostal,
		DestAreaID:     destAreaID,
		DestLatitude:   destLat,
		DestLongitude:  destLng,
		CourierCompany: courierCompany,
		CourierType:    courierType,
		DeliveryType:   "now",
		OrderNote:      order.OrderNumber,
		ReferenceID:    order.OrderNumber,
	}

	for _, item := range order.Items {
		req.Items = append(req.Items, logistics.ItemDetail{
			Name:        item.ProductName,
			Description: item.ProductName,
			Value:       item.ProductPrice,
			Weight:      200,
			Quantity:    item.Quantity,
		})
	}

	return req
}
