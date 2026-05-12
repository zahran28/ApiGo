package postgres

import (
	"context"
	"log/slog"
	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	"zaza/internal/pkg/apperror"

	"gorm.io/gorm"
)

type supportRepository struct {
	db *gorm.DB
}

func NewSupportRepository(db *gorm.DB) repository.SupportRepository {
	return &supportRepository{db: db}
}

func (r *supportRepository) Create(ctx context.Context, msg *entity.SupportMessage) error {
	return r.db.WithContext(ctx).Create(msg).Error
}

func (r *supportRepository) FindAll(ctx context.Context, page, limit int, status string) ([]entity.SupportMessage, int64, error) {
	var msgs []entity.SupportMessage
	var total int64

	db := r.db.WithContext(ctx).Model(&entity.SupportMessage{})
	if status == "ALL" {
		// Fetch all records, no status filter
	} else if status == "PENDING" {
		db = db.Where("status != 'RESOLVED'")
	} else if status != "" {
		db = db.Where("status = ?", status)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := db.Order("created_at DESC").Limit(limit).Offset((page - 1) * limit).Find(&msgs).Error; err != nil {
		return nil, 0, err
	}

	for _, m := range msgs {
		slog.Info("SupportRepository.FindAll found", "id", m.ID, "status", m.Status, "wa", m.RepliedViaWA, "email", m.RepliedViaEmail)
	}

	return msgs, total, nil
}

func (r *supportRepository) FindByID(ctx context.Context, id int64) (*entity.SupportMessage, error) {
	var msg entity.SupportMessage
	if err := r.db.WithContext(ctx).First(&msg, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperror.ErrNotFound
		}
		return nil, err
	}
	return &msg, nil
}

func (r *supportRepository) UpdateStatus(ctx context.Context, id int64, status string) error {
	return r.db.WithContext(ctx).Model(&entity.SupportMessage{}).Where("id = ?", id).Update("status", status).Error
}

func (r *supportRepository) Claim(ctx context.Context, id int64, staffID int64) error {
	result := r.db.WithContext(ctx).Model(&entity.SupportMessage{}).
		Where("id = ? AND (status = 'PENDING' OR (status = 'CLAIMED' AND claimed_by = ?))", id, staffID).
		Updates(map[string]interface{}{
			"status":     "CLAIMED",
			"claimed_by": staffID,
			"claimed_at": gorm.Expr("NOW()"),
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return apperror.New(409, "CONFLICT", "message already claimed by another staff")
	}

	return nil
}

func (r *supportRepository) Unclaim(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Model(&entity.SupportMessage{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     "PENDING",
			"claimed_by": nil,
			"claimed_at": nil,
		}).Error
}

func (r *supportRepository) MarkReplied(ctx context.Context, id int64, method string) error {
	field := ""
	if method == "email" {
		field = "replied_via_email"
	} else if method == "wa" {
		field = "replied_via_wa"
	}

	if field == "" {
		return apperror.ErrBadRequest
	}

	return r.db.WithContext(ctx).Model(&entity.SupportMessage{}).Where("id = ?", id).UpdateColumn(field, true).Error
}

func (r *supportRepository) UpdateInternalNotes(ctx context.Context, id int64, notes string) error {
	return r.db.WithContext(ctx).Model(&entity.SupportMessage{}).Where("id = ?", id).Update("internal_notes", notes).Error
}
