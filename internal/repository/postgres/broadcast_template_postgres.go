package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
)

type broadcastTemplateRepository struct {
	db *gorm.DB
}

func NewBroadcastTemplateRepository(db *gorm.DB) repository.BroadcastTemplateRepository {
	return &broadcastTemplateRepository{db: db}
}

func (r *broadcastTemplateRepository) Create(ctx context.Context, template *entity.BroadcastTemplate) error {
	return r.db.WithContext(ctx).Create(template).Error
}

func (r *broadcastTemplateRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.BroadcastTemplate, error) {
	var template entity.BroadcastTemplate
	if err := r.db.WithContext(ctx).First(&template, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &template, nil
}

func (r *broadcastTemplateRepository) List(ctx context.Context, limit, offset int) ([]entity.BroadcastTemplate, int64, error) {
	var templates []entity.BroadcastTemplate
	var total int64

	// Count total templates
	if err := r.db.WithContext(ctx).Model(&entity.BroadcastTemplate{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Fetch page
	if err := r.db.WithContext(ctx).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&templates).Error; err != nil {
		return nil, 0, err
	}

	return templates, total, nil
}

func (r *broadcastTemplateRepository) Update(ctx context.Context, template *entity.BroadcastTemplate) error {
	return r.db.WithContext(ctx).Save(template).Error
}

func (r *broadcastTemplateRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&entity.BroadcastTemplate{}, "id = ?", id).Error
}
