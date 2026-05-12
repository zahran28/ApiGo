package postgres

import (
	"context"
	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type refundRepository struct {
	db *gorm.DB
}

func NewRefundRepository(db *gorm.DB) repository.RefundRepository {
	return &refundRepository{db: db}
}

func (r *refundRepository) Create(ctx context.Context, tx *gorm.DB, refund *entity.RefundRequest) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.WithContext(ctx).Create(refund).Error
}

func (r *refundRepository) Update(ctx context.Context, tx *gorm.DB, refund *entity.RefundRequest) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.WithContext(ctx).Omit("User", "Order").Save(refund).Error
}

func (r *refundRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.RefundRequest, error) {
	var refund entity.RefundRequest
	if err := r.db.WithContext(ctx).Preload("Order").Preload("User").First(&refund, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &refund, nil
}

func (r *refundRepository) FindByOrderID(ctx context.Context, orderID int64) (*entity.RefundRequest, error) {
	var refund entity.RefundRequest
	if err := r.db.WithContext(ctx).First(&refund, "order_id = ?", orderID).Error; err != nil {
		return nil, err
	}
	return &refund, nil
}

func (r *refundRepository) FindAll(ctx context.Context, filter repository.RefundFilter) ([]entity.RefundRequest, int64, error) {
	var refunds []entity.RefundRequest
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.RefundRequest{})

	if filter.Status != repository.RefundStatusAll {
		query = query.Where("status = ?", filter.Status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (filter.Page - 1) * filter.Limit
	if err := query.Preload("Order").Preload("User").Limit(filter.Limit).Offset(offset).Order("created_at desc").Find(&refunds).Error; err != nil {
		return nil, 0, err
	}

	return refunds, total, nil
}

func (r *refundRepository) FindByUserID(ctx context.Context, userID int64, limit, offset int) ([]entity.RefundRequest, int64, error) {
	var refunds []entity.RefundRequest
	var total int64

	query := r.db.WithContext(ctx).Model(&entity.RefundRequest{}).Where("user_id = ?", userID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Preload("Order").Limit(limit).Offset(offset).Order("created_at desc").Find(&refunds).Error; err != nil {
		return nil, 0, err
	}
	return refunds, total, nil
}

func (r *refundRepository) UpdateStatus(ctx context.Context, tx *gorm.DB, id uuid.UUID, status string) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.WithContext(ctx).Model(&entity.RefundRequest{}).Where("id = ?", id).Update("status", status).Error
}

func (r *refundRepository) UpdateStatusWithRefundKey(ctx context.Context, tx *gorm.DB, id uuid.UUID, status entity.RefundStatus, refundKey string) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.WithContext(ctx).Model(&entity.RefundRequest{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":             status,
		"midtrans_refund_id": refundKey,
	}).Error
}
