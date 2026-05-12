package entity

import "time"

// StoreSetting merepresentasikan konfigurasi toko yang disimpan di database
type StoreSetting struct {
	ID          int64     `json:"id" gorm:"primaryKey"`
	Key         string    `json:"key" gorm:"uniqueIndex"`
	Value       string    `json:"value"`
	Label       string    `json:"label"`
	Group       string    `json:"group"`
	Type        string    `json:"type"`
	Description string    `json:"description"`
	UpdatedAt   time.Time `json:"updated_at"`
}
