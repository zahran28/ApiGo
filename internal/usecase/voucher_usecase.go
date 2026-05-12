package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"time"

	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	"zaza/internal/domain/usecase"
	"zaza/internal/pkg/apperror"

	"github.com/redis/go-redis/v9"
)

type voucherUsecase struct {
	repo     repository.VoucherRepository
	authRepo repository.AuthRepository
	rdb      *redis.Client
}

// NewVoucherUsecase membuat instance baru voucherUsecase.
func NewVoucherUsecase(repo repository.VoucherRepository, authRepo repository.AuthRepository, rdb *redis.Client) usecase.VoucherUsecase {
	return &voucherUsecase{repo: repo, authRepo: authRepo, rdb: rdb}
}

func (u *voucherUsecase) ValidateVoucher(ctx context.Context, userID int64, req *usecase.ValidateVoucherRequest) (*usecase.ValidateVoucherResponse, error) {
	code := strings.ToUpper(req.Code)
	v, err := u.repo.GetByCode(ctx, code)
	if err != nil || v == nil {
		slog.Warn("Voucher not found during validation", "code", code, "userID", userID)
		return nil, apperror.WithMessage(apperror.ErrNotFound, "voucher tidak ditemukan atau sudah tidak aktif")
	}

	slog.Info("Validating voucher", "code", v.Code, "userID", userID, "cartTotal", req.CartTotal, "minOrder", v.MinOrderValue)
	if req.CartTotal < v.MinOrderValue {
		return nil, apperror.WithMessage(apperror.ErrBadRequest, "total belanja belum mencapai nilai minimum")
	}

	now := time.Now()
	if now.Before(v.ValidFrom) || now.After(v.ValidUntil) {
		return nil, apperror.WithMessage(apperror.ErrBadRequest, "voucher tidak berlaku saat ini")
	}

	totalUsed, err := u.repo.CountUsage(ctx, v.ID)
	if err != nil {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "gagal menghitung penggunaan voucher")
	}
	if totalUsed >= v.UsageLimit {
		return nil, apperror.WithMessage(apperror.ErrBadRequest, "kuota penggunaan voucher telah habis")
	}

	// Resolve actual target User ID (Guest vs Registered)
	targetUserID := userID
	if targetUserID == 0 && req.Email != "" {
		// Attempt to resolve guest/registered user from email to check personal usage limits early
		uRec, err := u.authRepo.GetByEmail(ctx, req.Email)
		if err == nil && uRec != nil {
			targetUserID = uRec.ID
		}
	}

	if targetUserID > 0 {
		userUsed, err := u.repo.CountUserUsage(ctx, v.ID, targetUserID)
		if err != nil {
			return nil, apperror.WithMessage(apperror.ErrInternalServer, "gagal menghitung penggunaan voucher user")
		}
		if userUsed >= v.UsagePerUser {
			return nil, apperror.WithMessage(apperror.ErrBadRequest, "Anda telah mencapai batas penggunaan voucher ini")
		}
	}

	discount := u.calculateDiscount(v, req.CartTotal)
	slog.Info("[Voucher] Discount applied", 
		"code", v.Code, 
		"type", v.DiscountType, 
		"value", v.DiscountValue, 
		"cartTotal", req.CartTotal, 
		"result", discount)

	return &usecase.ValidateVoucherResponse{
		Code:           v.Code,
		DiscountAmount: discount,
		FinalTotal:     req.CartTotal - discount,
		Message:        "Voucher valid",
	}, nil
}

func (u *voucherUsecase) ApplyVoucher(ctx context.Context, userID int64, req *usecase.ApplyVoucherRequest) (*usecase.ValidateVoucherResponse, error) {
	validateReq := &usecase.ValidateVoucherRequest{Code: req.Code, CartTotal: req.CartTotal}
	result, err := u.ValidateVoucher(ctx, userID, validateReq)
	if err != nil {
		return nil, err
	}

	v, err := u.repo.GetByCode(ctx, req.Code)
	if err != nil || v == nil {
		return nil, apperror.WithMessage(apperror.ErrNotFound, "voucher tidak ditemukan")
	}

	lockKey := fmt.Sprintf("voucher:lock:%d:%d", v.ID, userID)
	locked, err := u.rdb.SetNX(ctx, lockKey, "locked", 30*time.Second).Result()
	if err != nil {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "cache error")
	}
	if !locked {
		return nil, apperror.WithMessage(apperror.ErrConflict, "voucher sedang diproses")
	}
	defer u.rdb.Del(ctx, lockKey)

	usage := &entity.VoucherUsage{
		VoucherID: v.ID,
		UserID:    userID,
		OrderID:   &req.OrderID,
	}
	slog.Info("Recording voucher usage", "voucherID", v.ID, "userID", userID, "orderID", req.OrderID)
	if err := u.repo.RecordUsage(ctx, usage); err != nil {
		slog.Error("Failed to record voucher usage", "err", err, "voucherID", v.ID)
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "gagal mencatat penggunaan voucher")
	}

	result.Message = "voucher berhasil digunakan"
	return result, nil
}

func (u *voucherUsecase) CreateVoucher(ctx context.Context, req *usecase.CreateVoucherRequest) (*entity.Voucher, error) {
	v := &entity.Voucher{
		Code:           req.Code,
		DiscountType:   req.DiscountType,
		DiscountValue:  req.DiscountValue,
		MinOrderValue:  req.MinOrderValue,
		MaxDiscountCap: req.MaxDiscountCap,
		ValidFrom:      req.ValidFrom,
		ValidUntil:     req.ValidUntil,
		UsageLimit:     req.UsageLimit,
		UsagePerUser:   req.UsagePerUser,
		IsActive:       req.IsActive,
	}
	if err := u.repo.Create(ctx, v); err != nil {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "gagal membuat voucher")
	}
	return v, nil
}

func (u *voucherUsecase) UpdateVoucher(ctx context.Context, id int64, req *usecase.CreateVoucherRequest) error {
	v := &entity.Voucher{
		ID:             id,
		DiscountType:   req.DiscountType,
		DiscountValue:  req.DiscountValue,
		MinOrderValue:  req.MinOrderValue,
		MaxDiscountCap: req.MaxDiscountCap,
		ValidFrom:      req.ValidFrom,
		ValidUntil:     req.ValidUntil,
		UsageLimit:     req.UsageLimit,
		UsagePerUser:   req.UsagePerUser,
		IsActive:       req.IsActive,
	}
	if err := u.repo.Update(ctx, v); err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "gagal memperbarui voucher")
	}
	return nil
}

func (u *voucherUsecase) DeactivateVoucher(ctx context.Context, id int64) error {
	if err := u.repo.Deactivate(ctx, id); err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "gagal menonaktifkan voucher")
	}
	return nil
}

func (u *voucherUsecase) ListVouchers(ctx context.Context, page, limit int) ([]usecase.VoucherDetailResponse, int64, error) {
	vouchers, total, err := u.repo.List(ctx, page, limit)
	if err != nil {
		return nil, 0, apperror.WithMessage(apperror.ErrInternalServer, "gagal mengambil daftar voucher")
	}

	res := make([]usecase.VoucherDetailResponse, 0, len(vouchers))
	for _, v := range vouchers {
		res = append(res, usecase.VoucherDetailResponse{
			ID:             v.ID,
			Code:           v.Code,
			DiscountType:   v.DiscountType,
			DiscountValue:  v.DiscountValue,
			MinOrderValue:  v.MinOrderValue,
			MaxDiscountCap: v.MaxDiscountCap,
			ValidFrom:      v.ValidFrom,
			ValidUntil:     v.ValidUntil,
			UsageLimit:     v.UsageLimit,
			UsagePerUser:   v.UsagePerUser,
			IsActive:       v.IsActive,
			TotalUsed:      v.TotalUsed,
		})
	}
	return res, total, nil
}

func (u *voucherUsecase) calculateDiscount(v *entity.Voucher, cartTotal float64) float64 {
	var discount float64
	switch v.DiscountType {
	case entity.DiscountTypePercentage:
		discount = cartTotal * (v.DiscountValue / 100)
		if v.MaxDiscountCap != nil && *v.MaxDiscountCap > 0 && discount > *v.MaxDiscountCap {
			discount = *v.MaxDiscountCap
		}
	case entity.DiscountTypeFixedAmount:
		discount = v.DiscountValue
	}
	return math.Min(discount, cartTotal)
}
