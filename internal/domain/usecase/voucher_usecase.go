package usecase

import (
	"context"
	"time"
	"zaza/internal/domain/entity"
)

// ============================================================
// REQUEST DTOs
// ============================================================

type ValidateVoucherRequest struct {
	Code      string  `json:"code" validate:"required"`
	CartTotal float64 `json:"cart_total" validate:"required,gt=0"`
	Email     string  `json:"email,omitempty"`
}

type ApplyVoucherRequest struct {
	Code      string  `json:"code" validate:"required"`
	OrderID   int64   `json:"order_id" validate:"required"`
	CartTotal float64 `json:"cart_total" validate:"required,gt=0"`
}

type CreateVoucherRequest struct {
	Code           string              `json:"code" validate:"required"`
	DiscountType   entity.DiscountType `json:"discount_type" validate:"required,oneof=percentage fixed_amount"`
	DiscountValue  float64             `json:"discount_value" validate:"required,gt=0"`
	MinOrderValue  float64             `json:"min_order_value"`
	MaxDiscountCap *float64            `json:"max_discount_cap"`
	ValidFrom      time.Time           `json:"valid_from" validate:"required"`
	ValidUntil     time.Time           `json:"valid_until" validate:"required,gtfield=ValidFrom"`
	UsageLimit     int                 `json:"usage_limit" validate:"required,gt=0"`
	UsagePerUser   int                 `json:"usage_per_user" validate:"required,gt=0"`
	IsActive       bool                `json:"is_active"`
}

// ============================================================
// RESPONSE DTOs
// ============================================================

type ValidateVoucherResponse struct {
	Code           string  `json:"code"`
	DiscountAmount float64 `json:"discount_amount"`
	FinalTotal     float64 `json:"final_total"`
	Message        string  `json:"message"`
}

type VoucherDetailResponse struct {
	ID              int64               `json:"id"`
	Code            string              `json:"code"`
	DiscountType    entity.DiscountType `json:"discount_type"`
	DiscountValue   float64             `json:"discount_value"`
	MinOrderValue   float64             `json:"min_order_value"`
	MaxDiscountCap  *float64            `json:"max_discount_cap,omitempty"`
	ValidFrom       time.Time           `json:"valid_from"`
	ValidUntil      time.Time           `json:"valid_until"`
	UsageLimit      int                 `json:"usage_limit"`
	UsagePerUser    int                 `json:"usage_per_user"`
	IsActive        bool                `json:"is_active"`
	TotalUsed       int                 `json:"total_used"`
}

// ============================================================
// USECASE INTERFACE
// ============================================================

type VoucherUsecase interface {
	ValidateVoucher(ctx context.Context, userID int64, req *ValidateVoucherRequest) (*ValidateVoucherResponse, error)
	ApplyVoucher(ctx context.Context, userID int64, req *ApplyVoucherRequest) (*ValidateVoucherResponse, error)
	CreateVoucher(ctx context.Context, req *CreateVoucherRequest) (*entity.Voucher, error)
	UpdateVoucher(ctx context.Context, id int64, req *CreateVoucherRequest) error
	DeactivateVoucher(ctx context.Context, id int64) error
	ListVouchers(ctx context.Context, page, limit int) ([]VoucherDetailResponse, int64, error)
}
