package entity

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Product merepresentasikan entitas produk dalam sistem.
type Product struct {
	ID              uuid.UUID       `json:"id" gorm:"primaryKey;type:uuid;default:uuid_generate_v4()"`
	CategoryID      *uuid.UUID      `json:"category_id,omitempty"`
	Category        *Category       `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
	SKU             string          `json:"sku" gorm:"uniqueIndex"`
	Name            string          `json:"name"`
	Slug            string          `json:"slug" gorm:"uniqueIndex"`
	Description     string          `json:"description"`
	Price           float64         `json:"price"`
	OriginalPrice   float64         `json:"original_price"`
	DiscountStartAt *time.Time      `json:"discount_start_at"`
	DiscountEndAt   *time.Time      `json:"discount_end_at"`
	Stock           int             `json:"stock"`
	Attributes      json.RawMessage `json:"attributes" gorm:"type:jsonb"`
	Images          json.RawMessage `json:"images" gorm:"type:jsonb"`
	Weight          int             `json:"weight" gorm:"default:0"`
	IsActive        bool            `json:"is_active" gorm:"default:true"`
	MetaTitle       string          `json:"meta_title"`
	MetaDescription string          `json:"meta_description"`
	Badge           string          `json:"badge"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
	DeletedAt       gorm.DeletedAt  `json:"-" gorm:"index"`
}

// AdjustStock updates the stock of the product. Handles size-specific stock in Attributes if size is provided.
func (p *Product) AdjustStock(size string, amount int) error {
	if size != "" && len(p.Attributes) > 0 {
		var attrs struct {
			Sizes []struct {
				Name  string `json:"name"`
				Stock int    `json:"stock"`
			} `json:"sizes"`
		}
		
		if err := json.Unmarshal(p.Attributes, &attrs); err == nil && len(attrs.Sizes) > 0 {
			found := false
			for i, s := range attrs.Sizes {
				if strings.EqualFold(s.Name, size) {
					// Check if decrementing would lead to negative stock
					if amount < 0 && s.Stock < (-amount) {
						return fmt.Errorf("stok ukuran %s tidak mencukupi untuk dikurangi", size)
					}
					attrs.Sizes[i].Stock += amount
					found = true
					break
				}
			}
			
			if found {
				updatedAttrs, _ := json.Marshal(attrs)
				p.Attributes = updatedAttrs
				// Also update total stock
				if amount < 0 && p.Stock < (-amount) {
					p.Stock = 0
				} else {
					p.Stock += amount
				}
				return nil
			}
		}
	}

	// Default to global stock adjustment
	if amount < 0 && p.Stock < (-amount) {
		return fmt.Errorf("stok produk %s tidak mencukupi", p.Name)
	}
	p.Stock += amount
	return nil
}

// DeductStock is a legacy wrapper for AdjustStock that subtracts quantity.
func (p *Product) DeductStock(size string, quantity int) error {
	return p.AdjustStock(size, -quantity)
}
