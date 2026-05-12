package entity

import (
	"time"

	"github.com/google/uuid"
)

// WishlistItem merepresentasikan satu produk dalam wishlist user.
type WishlistItem struct {
	ID          int64     `json:"id" gorm:"primaryKey"`
	UserID      int64     `json:"user_id" gorm:"index"`
	ProductID   uuid.UUID `json:"product_id" gorm:"type:uuid;index"`
	CreatedAt   time.Time `json:"created_at"`

	// Product snapshot fields — populated by JOIN query in Repository
	ProductName  string  `json:"product_name" gorm:"-"`
	ProductPrice float64 `json:"price" gorm:"-"`
	ProductSlug  string  `json:"slug" gorm:"-"`
	ThumbnailURL string  `json:"thumbnail_url" gorm:"-"`
	IsAvailable  bool    `json:"is_available" gorm:"-"`
}
