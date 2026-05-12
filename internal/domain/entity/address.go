package entity

import (
	"time"

	"gorm.io/gorm"
)

// Address represents a user's shipping address.
type Address struct {
	ID           int64          `json:"id" gorm:"primaryKey"`
	UserID       int64          `json:"user_id" gorm:"index;not null"`
	Title        string         `json:"title" gorm:"not null"` // e.g. "Rumah", "Kantor"
	Recipient    string         `json:"recipient" gorm:"not null"`
	Phone        string         `json:"phone" gorm:"not null"`
	Email        string         `json:"email"`
	AddressLine1 string         `json:"address_line1" gorm:"not null"`
	AddressLine2 string         `json:"address_line2"`
	AreaID       string         `json:"area_id"`                            // Biteship area ID for accurate shipping rates
	ProvinceID   string         `json:"province_id" gorm:"not null"`
	Province     string         `json:"province" gorm:"not null"`
	CityID       string         `json:"city_id" gorm:"not null"`
	City         string         `json:"city" gorm:"not null"`
	SubdistrictID string        `json:"subdistrict_id"`
	Subdistrict  string         `json:"subdistrict"`
	PostalCode   string         `json:"postal_code" gorm:"not null"`
	Country      string         `json:"country" gorm:"not null;default:'ID'"` // ISO country code
	Latitude     *float64       `json:"latitude"`
	Longitude    *float64       `json:"longitude"`
	IsPrimary    bool           `json:"is_primary" gorm:"default:false"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}
