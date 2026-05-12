package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TaxConfigApplyTo string

const (
	TaxApplyToAll      TaxConfigApplyTo = "all"
	TaxApplyToCategory TaxConfigApplyTo = "category"
	TaxApplyToProduct  TaxConfigApplyTo = "product"
)

// TaxConfig represents an item-level tax configuration
type TaxConfig struct {
	ID          uuid.UUID      `json:"id" gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Name        string         `json:"name" gorm:"type:varchar(255);not null"`
	Rate        float64        `json:"rate" gorm:"type:decimal(5,4);not null"`
	IsActive    bool           `json:"is_active" gorm:"default:true"`
	ApplyTo     TaxConfigApplyTo `json:"apply_to" gorm:"type:tax_config_apply_to;default:'all';not null"`
	CategoryIDs []byte         `json:"category_ids,omitempty" gorm:"type:jsonb"`
	ProductIDs  []byte         `json:"product_ids,omitempty" gorm:"type:jsonb"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

// Check before save
func (t *TaxConfig) BeforeCreate(tx *gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	if t.CategoryIDs == nil {
		t.CategoryIDs = []byte("[]")
	}
	if t.ProductIDs == nil {
		t.ProductIDs = []byte("[]")
	}
	return nil
}
