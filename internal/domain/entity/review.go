package entity

import (
	"time"
	"gorm.io/gorm"
)

// Review represents a product review submitted by a user for a specific order interaction
type Review struct {
	ID        int64          `json:"id" gorm:"primaryKey"`
	UserID    int64          `json:"user_id" gorm:"not null"`
	ProductID string         `json:"product_id" gorm:"not null"`
	OrderID   int64          `json:"order_id" gorm:"not null"` // To enforce social proof (must have ordered)
	Rating    int            `json:"rating" gorm:"not null"`
	Comment   string         `json:"comment"`
	// Admin reply fields
	AdminReply *string        `json:"admin_reply,omitempty" gorm:"type:text"`
	RepliedAt  *time.Time     `json:"replied_at,omitempty"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`

	// Denormalized fields (populated by JOIN query, not stored in DB)
	UserName    string `json:"user_name,omitempty" gorm:"-"`
	ProductName string `json:"product_name,omitempty" gorm:"-"`
}
