package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Category merepresentasikan entitas kategori produk.
type Category struct {
	ID              uuid.UUID      `json:"id" gorm:"primaryKey;type:uuid;default:uuid_generate_v4()"`
	Name            string         `json:"name"`
	Slug            string         `json:"slug" gorm:"uniqueIndex"`
	Description     string         `json:"description"`
	MetaTitle       string         `json:"meta_title"`
	MetaDescription string         `json:"meta_description"`
	IsFeatured      bool           `json:"is_featured" gorm:"default:false"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `json:"-" gorm:"index"`
}
