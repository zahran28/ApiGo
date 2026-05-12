package postgres

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
)

type taxConfigRepository struct {
	db *gorm.DB
}

func NewTaxConfigRepository(db *gorm.DB) repository.TaxConfigRepository {
	return &taxConfigRepository{db: db}
}

func (r *taxConfigRepository) FindAll(ctx context.Context, onlyActive bool) ([]entity.TaxConfig, error) {
	var configs []entity.TaxConfig
	query := r.db.WithContext(ctx)
	if onlyActive {
		query = query.Where("is_active = ?", true)
	}
	err := query.Find(&configs).Error
	return configs, err
}

func (r *taxConfigRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.TaxConfig, error) {
	var config entity.TaxConfig
	err := r.db.WithContext(ctx).First(&config, "id = ?", id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil // Return nil, nil when not found to easily handle it in usecase
		}
		return nil, err
	}
	return &config, nil
}

func (r *taxConfigRepository) Create(ctx context.Context, config *entity.TaxConfig) error {
	return r.db.WithContext(ctx).Create(config).Error
}

func (r *taxConfigRepository) Update(ctx context.Context, config *entity.TaxConfig) error {
	return r.db.WithContext(ctx).Save(config).Error
}

func (r *taxConfigRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&entity.TaxConfig{}, "id = ?", id).Error
}
