package entity

import (
	"time"
)

// DiscountType mendefinisikan jenis diskon yang tersedia.
type DiscountType string

const (
	DiscountTypePercentage  DiscountType = "percentage"
	DiscountTypeFixedAmount DiscountType = "fixed_amount"
)

// Voucher merepresentasikan entitas kupon diskon.
type Voucher struct {
	ID              int64        `json:"id" gorm:"primaryKey"`
	Code            string       `json:"code" gorm:"uniqueIndex"`
	DiscountType    DiscountType `json:"discount_type"`
	DiscountValue   float64      `json:"discount_value"`
	MinOrderValue   float64      `json:"min_order_value"`
	MaxDiscountCap  *float64     `json:"max_discount_cap,omitempty"`
	ValidFrom       time.Time    `json:"valid_from"`
	ValidUntil      time.Time    `json:"valid_until"`
	UsageLimit      int          `json:"usage_limit"`
	UsagePerUser    int          `json:"usage_per_user"`
	IsActive        bool         `json:"is_active" gorm:"default:true"`
	CreatedAt       time.Time    `json:"created_at"`
	UpdatedAt       time.Time    `json:"updated_at"`
	TotalUsed       int          `json:"total_used,omitempty"` // for admin stats
}

// VoucherUsage merepresentasikan riwayat penggunaan voucher.
type VoucherUsage struct {
	ID        int64     `json:"id" gorm:"primaryKey"`
	VoucherID int64     `json:"voucher_id" gorm:"index"`
	UserID    int64     `json:"user_id" gorm:"index"`
	OrderID   *int64    `json:"order_id,omitempty" gorm:"index"` // BIGINT (matches orders.id)
	UsedAt    time.Time `json:"used_at"`
}
