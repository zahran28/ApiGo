package usecase

import (
	"context"

	"github.com/google/uuid"
	"zaza/internal/domain/entity"
)

type TaxConfigDTO struct {
	ID          uuid.UUID               `json:"id"`
	Name        string                  `json:"name"`
	Rate        float64                 `json:"rate"`
	IsActive    bool                    `json:"is_active"`
	ApplyTo     entity.TaxConfigApplyTo `json:"apply_to"`
	CategoryIDs []string                `json:"category_ids,omitempty"`
	ProductIDs  []string                `json:"product_ids,omitempty"`
}

type TaxConfigUsecase interface {
	GetAllTaxes(ctx context.Context, onlyActive bool) ([]entity.TaxConfig, error)
	GetTaxByID(ctx context.Context, id uuid.UUID) (*entity.TaxConfig, error)
	CreateTax(ctx context.Context, req *TaxConfigDTO) (*entity.TaxConfig, error)
	UpdateTax(ctx context.Context, id uuid.UUID, req *TaxConfigDTO) (*entity.TaxConfig, error)
	DeleteTax(ctx context.Context, id uuid.UUID) error
	ToggleTaxStatus(ctx context.Context, id uuid.UUID) (*entity.TaxConfig, error)
}
