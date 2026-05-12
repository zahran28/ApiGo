package usecase

import (
	"context"
	"zaza/internal/domain/entity"

	"github.com/google/uuid"
)

type RefundUsecase interface {
	RequestRefund(ctx context.Context, userID int64, orderID int64, req RefundRequestDTO) (*entity.RefundRequest, error)
	GetRefundByOrderID(ctx context.Context, orderID int64, userID int64) (*entity.RefundRequest, error)
	GetUserRefunds(ctx context.Context, userID int64, limit, page int) ([]entity.RefundRequest, int64, error)
	AdminGetAllRefunds(ctx context.Context, filter RefundFilter) ([]entity.RefundRequest, int64, error)
	AdminGetRefundByID(ctx context.Context, id uuid.UUID) (*entity.RefundRequest, error)
	AdminApproveRefund(ctx context.Context, adminID int64, refundID uuid.UUID) (*entity.RefundRequest, error)
	AdminRejectRefund(ctx context.Context, adminID int64, refundID uuid.UUID, note string) (*entity.RefundRequest, error)
}

type RefundRequestDTO struct {
	Reason         string                      `json:"reason" validate:"required"`
	ReasonCategory entity.RefundReasonCategory `json:"reason_category" validate:"required"`
}

type RefundFilter struct {
	Status string `json:"status"`
	Page   int    `json:"page"`
	Limit  int    `json:"limit"`
}
