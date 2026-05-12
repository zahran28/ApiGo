package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"
	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	"zaza/internal/domain/usecase"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/midtrans"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type refundUsecase struct {
	refundRepo   repository.RefundRepository
	orderRepo    repository.OrderRepository
	notifUsecase usecase.NotificationUsecase
	midtrans     midtrans.PaymentGateway
}

func NewRefundUsecase(
	refundRepo repository.RefundRepository,
	orderRepo repository.OrderRepository,
	notifUsecase usecase.NotificationUsecase,
	midtrans midtrans.PaymentGateway,
) usecase.RefundUsecase {
	return &refundUsecase{
		refundRepo:   refundRepo,
		orderRepo:    orderRepo,
		notifUsecase: notifUsecase,
		midtrans:     midtrans,
	}
}

func (u *refundUsecase) RequestRefund(ctx context.Context, userID int64, orderID int64, req usecase.RefundRequestDTO) (*entity.RefundRequest, error) {
	// 1. Get Order
	order, err := u.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return nil, apperror.WithMessage(apperror.ErrNotFound, "Pesanan tidak ditemukan")
	}

	// 2. Validate Ownership
	if order.UserID != userID {
		return nil, apperror.ErrForbidden
	}

	// 3. Validate Status
	// Refund untuk order yang belum dikirim: PENDING & ORDER
	// Refund untuk order DONE (sudah diterima): diizinkan maksimal 3 hari setelah selesai, untuk kasus barang cacat/tidak sesuai
	switch order.Status {
	case entity.OrderStatusPending, entity.OrderStatusOrder:
		// Allowed - order belum diproses
	case entity.OrderStatusDone:
		if order.UpdatedAt.IsZero() || time.Since(order.UpdatedAt) > 72*time.Hour {
			return nil, apperror.WithMessage(apperror.ErrBadRequest, "Refund sudah melewati batas waktu 3 hari setelah pesanan selesai.")
		}
		if req.ReasonCategory != "wrong_item" && req.ReasonCategory != "other" {
			return nil, apperror.WithMessage(apperror.ErrBadRequest, "Refund untuk pesanan yang sudah diterima hanya bisa dilakukan untuk alasan barang tidak sesuai atau rusak.")
		}
	default:
		return nil, apperror.WithMessage(apperror.ErrBadRequest, "Refund tidak bisa dilakukan, pesanan sedang diproses atau dikirim.")
	}

	// 4. Check Duplicate (Idempotency) & Retry Logic
	existing, _ := u.refundRepo.FindByOrderID(ctx, orderID)
	
	var refund *entity.RefundRequest
	isRetry := false

	if existing != nil {
		switch existing.Status {
		case entity.RefundStatusApproved:
			// IDEMPOTENCY SYNC: If refund is approved but order is not REFUNDED, force sync it.
			if order.Status != entity.OrderStatusRefunded {
				slog.Info("Idempotency Sync: Force marking order as REFUNDED", "order", order.OrderNumber)
				_ = u.orderRepo.UpdateStatus(ctx, order.ID, repository.UpdateOrderStatusParam{Status: entity.OrderStatusRefunded})
			}
			return existing, nil
		case entity.RefundStatusPending, entity.RefundStatusProcessing:
			return nil, apperror.WithMessage(apperror.ErrConflict, "Refund sedang diproses. Mohon tunggu beberapa saat.")
		case entity.RefundStatusRejected:
			return nil, apperror.WithMessage(apperror.ErrBadRequest, fmt.Sprintf("Permintaan refund sebelumnya ditolak: %s", existing.AdminNote))
		case "gateway_error":
			// ⚡ RETRY LOGIC: If it failed at gateway before, we reuse the record and try again.
			slog.Info("Retrying refund for order previously failed at gateway", "order", order.OrderNumber, "refund_id", existing.ID)
			refund = existing
			isRetry = true
		default:
			// Default fallback: treat other states as 'already exists' but return success to avoid error loops
			return existing, nil
		}
	}

	// 5. Calculate Fees (User bears the admin fee)
	const adminFee = 5000.0
	refundAmount := order.GrandTotal
	netRefund := refundAmount - adminFee
	if netRefund < 0 {
		netRefund = 0
	}

	if !isRetry {
		// New request preparation
		now := time.Now()
		refund = &entity.RefundRequest{
			ID:              uuid.New(), // Ensure ID is set here for new requests
			OrderID:         orderID,
			UserID:          userID,
			Reason:          req.Reason,
			ReasonCategory:  req.ReasonCategory,
			Status:          entity.RefundStatusProcessing,
			RefundAmount:    refundAmount,
			AdminFee:        adminFee,
			NetRefundAmount: netRefund,
			RefundMethod:    order.PaymentMethod,
			ProcessedAt:     &now,
		}

		// Step 1: Persist refund record in 'processing' state
		if err := u.refundRepo.Create(ctx, u.orderRepo.GetDB(), refund); err != nil {
			return nil, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to create refund record", err)
		}
	} else {
		// Update existing record to processing before retrying gateway
		_ = u.refundRepo.UpdateStatus(ctx, u.orderRepo.GetDB(), refund.ID, string(entity.RefundStatusProcessing))
	}

	// Step 2: Attempt Gateway Refund (Midtrans)
	res, mErr := u.midtrans.RefundTransaction(ctx, order.OrderNumber, int64(netRefund), "Fully Automated Refund")
	if mErr != nil {
		// Gateway failed — update refund status back to 'gateway_error'
		slog.Error("Midtrans Refund Retry/Attempt Failed", "error", mErr, "order", order.OrderNumber, "refund_id", refund.ID)
		_ = u.refundRepo.UpdateStatus(ctx, u.orderRepo.GetDB(), refund.ID, "gateway_error")
		return nil, apperror.Wrap(http.StatusBadGateway, "REFUND_FAILED", "Gagal memproses pengembalian dana ke payment gateway (Midtrans Error)", mErr)
	}

	// Step 3: Gateway succeeded — commit approved status and order update atomically
	err = u.orderRepo.WithTx(ctx, func(txRepo repository.OrderRepository) error {
		// a. Update Refund to Approved with gateway reference
		refund.Status = entity.RefundStatusApproved
		refund.MidtransRefundID = res.RefundKey
		if err := u.refundRepo.UpdateStatusWithRefundKey(ctx, txRepo.GetDB(), refund.ID, entity.RefundStatusApproved, res.RefundKey); err != nil {
			return err
		}

		// b. Update Order Status to REFUNDED
		if err := txRepo.UpdateStatus(ctx, orderID, repository.UpdateOrderStatusParam{
			Status: entity.OrderStatusRefunded,
		}); err != nil {
			return err
		}

		// c. Create Order History
		_ = txRepo.CreateHistory(ctx, &entity.OrderStatusHistory{
			OrderID:     orderID,
			Status:      entity.OrderStatusRefunded,
			Description: "Refund otomatis diproses atas permintaan pelanggan.",
		})

		return nil
	})

	if err != nil {
		slog.Error("CRITICAL: Failed to commit refund approval to DB after gateway success — needs manual reconciliation",
			"error", err, "orderID", orderID, "refundKey", res.RefundKey, "refund_id", refund.ID)
		return nil, fmt.Errorf("gagal mencatat refund di database: %w", err)
	}

	// 8. Send Notifications (SSE + Email)
	// CRIT-V2-05: Guard against nil order.User to prevent panic if user record is missing
	userName := "Customer"
	if order.User != nil {
		userName = order.User.Name
	}
	u.notifUsecase.NotifyRefundSuccess(ctx, userID, usecase.RefundNotificationData{
		UserName:    userName,
		OrderNumber: order.OrderNumber,
		OrderTotal:  fmt.Sprintf("%.0f", refundAmount),
		TaxAmount:   fmt.Sprintf("%.0f", order.TotalTaxAmount),
		AdminFee:    fmt.Sprintf("%.0f", adminFee),
		NetRefund:   fmt.Sprintf("%.0f", netRefund),
	})

	return refund, nil
}

func (u *refundUsecase) GetRefundByOrderID(ctx context.Context, orderID int64, userID int64) (*entity.RefundRequest, error) {
	refund, err := u.refundRepo.FindByOrderID(ctx, orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.ErrNotFound
		}
		return nil, err
	}

	if refund.UserID != userID {
		return nil, apperror.ErrForbidden
	}

	return refund, nil
}

func (u *refundUsecase) GetUserRefunds(ctx context.Context, userID int64, limit, page int) ([]entity.RefundRequest, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	offset := (page - 1) * limit
	return u.refundRepo.FindByUserID(ctx, userID, limit, offset)
}

func (u *refundUsecase) AdminGetAllRefunds(ctx context.Context, filter usecase.RefundFilter) ([]entity.RefundRequest, int64, error) {
	repoFilter := repository.RefundFilter{
		Status: repository.RefundStatus(filter.Status),
		Page:   filter.Page,
		Limit:  filter.Limit,
	}
	if repoFilter.Page < 1 {
		repoFilter.Page = 1
	}
	if repoFilter.Limit < 1 {
		repoFilter.Limit = 10
	}

	return u.refundRepo.FindAll(ctx, repoFilter)
}

func (u *refundUsecase) AdminGetRefundByID(ctx context.Context, id uuid.UUID) (*entity.RefundRequest, error) {
	return u.refundRepo.FindByID(ctx, id)
}

func (u *refundUsecase) AdminApproveRefund(ctx context.Context, adminID int64, refundID uuid.UUID) (*entity.RefundRequest, error) {
	// 1. Get Refund
	refund, err := u.refundRepo.FindByID(ctx, refundID)
	if err != nil {
		return nil, apperror.ErrNotFound
	}

	if refund.Status != entity.RefundStatusPending {
		return nil, apperror.WithMessage(apperror.ErrBadRequest, "Hanya refund 'pending' yang bisa disetujui")
	}

	// 2. Call Midtrans Refund API
	res, err := u.midtrans.RefundTransaction(ctx, refund.Order.OrderNumber, int64(refund.NetRefundAmount), "Admin Approved Refund")
	if err != nil {
		slog.Error("Failed to call Midtrans Refund", "error", err, "order_number", refund.Order.OrderNumber)
		return nil, apperror.WithMessage(apperror.ErrBadRequest, fmt.Sprintf("Midtrans menolak refund: %v", err))
	}

	// 3. Update Refund & Order (Transaction)
	now := time.Now()
	err = u.orderRepo.WithTx(ctx, func(txRepo repository.OrderRepository) error {
		// Update Refund
		refund.Status = entity.RefundStatusApproved
		refund.MidtransRefundID = res.RefundKey
		refund.ProcessedBy = &adminID
		refund.ProcessedAt = &now
		if err := u.refundRepo.Update(ctx, txRepo.GetDB(), refund); err != nil {
			return err
		}

		// Update Order Status
		if err := txRepo.UpdateStatus(ctx, refund.OrderID, repository.UpdateOrderStatusParam{
			Status: entity.OrderStatusRefunded,
		}); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	// 4. Notify User
	u.notifUsecase.CreateNotification(ctx, &entity.Notification{
		UserID: refund.UserID,
		Title:  "Refund Disetujui",
		Message: fmt.Sprintf("Refund untuk pesanan %s telah disetujui. Dana akan dikembalikan sesuai metode pembayaran Anda.", refund.Order.OrderNumber),
	})

	return refund, nil
}

func (u *refundUsecase) AdminRejectRefund(ctx context.Context, adminID int64, refundID uuid.UUID, note string) (*entity.RefundRequest, error) {
	// 1. Get Refund
	refund, err := u.refundRepo.FindByID(ctx, refundID)
	if err != nil {
		return nil, apperror.ErrNotFound
	}

	if refund.Status != entity.RefundStatusPending {
		return nil, apperror.WithMessage(apperror.ErrBadRequest, "Hanya refund 'pending' yang bisa ditolak")
	}

	// 2. Update Status
	now := time.Now()
	refund.Status = entity.RefundStatusRejected
	refund.AdminNote = note
	refund.ProcessedBy = &adminID
	refund.ProcessedAt = &now

	if err := u.orderRepo.WithTx(ctx, func(txRepo repository.OrderRepository) error {
		return u.refundRepo.Update(ctx, txRepo.GetDB(), refund)
	}); err != nil {
		return nil, err
	}

	// 3. Notify User
	u.notifUsecase.CreateNotification(ctx, &entity.Notification{
		UserID: refund.UserID,
		Title:  "Refund Ditolak",
		Message: fmt.Sprintf("Permintaan refund untuk pesanan %s ditolak: %s", refund.Order.OrderNumber, note),
	})

	return refund, nil
}
