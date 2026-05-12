package repository

import (
	"context"
	"zaza/internal/domain/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RefundRepository interface {
	Create(ctx context.Context, tx *gorm.DB, refund *entity.RefundRequest) error
	Update(ctx context.Context, tx *gorm.DB, refund *entity.RefundRequest) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.RefundRequest, error)
	FindByOrderID(ctx context.Context, orderID int64) (*entity.RefundRequest, error)
	FindAll(ctx context.Context, filter RefundFilter) ([]entity.RefundRequest, int64, error)
	FindByUserID(ctx context.Context, userID int64, limit, offset int) ([]entity.RefundRequest, int64, error)
	UpdateStatus(ctx context.Context, tx *gorm.DB, id uuid.UUID, status string) error
	UpdateStatusWithRefundKey(ctx context.Context, tx *gorm.DB, id uuid.UUID, status entity.RefundStatus, refundKey string) error
}

type RefundFilter struct {
	Status RefundStatus `json:"status"`
	Page   int          `json:"page"`
	Limit  int          `json:"limit"`
}

type RefundStatus string
const (
	RefundStatusAll        RefundStatus = "all"
	RefundStatusPending    RefundStatus = "pending"
	RefundStatusProcessing RefundStatus = "processing"
	RefundStatusApproved   RefundStatus = "approved"
	RefundStatusRejected   RefundStatus = "rejected"
	RefundStatusProcessed  RefundStatus = "processed"
)
