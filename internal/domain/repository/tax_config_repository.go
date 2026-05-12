package repository

import (
	"context"

	"github.com/google/uuid"
	"zaza/internal/domain/entity"
)

type TaxConfigRepository interface {
	FindAll(ctx context.Context, onlyActive bool) ([]entity.TaxConfig, error)
	FindByID(ctx context.Context, id uuid.UUID) (*entity.TaxConfig, error)
	Create(ctx context.Context, config *entity.TaxConfig) error
	Update(ctx context.Context, config *entity.TaxConfig) error
	Delete(ctx context.Context, id uuid.UUID) error
}
