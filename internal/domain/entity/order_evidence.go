package entity

import (
	"time"

	"gorm.io/gorm"
)

// EvidenceStage represents the logistics stage for evidence uploads.
const (
	EvidenceStageGudang   = "gudang"
	EvidenceStagePacking  = "packing"
	EvidenceStageDelivery = "delivery"
)

// OrderEvidence stores photo evidence uploaded by staff at each logistics stage.
type OrderEvidence struct {
	ID        int64          `json:"id" gorm:"primaryKey"`
	OrderID   int64          `json:"order_id" gorm:"index;not null"`
	Stage     string         `json:"stage" gorm:"not null"` // gudang, packing, delivery
	ImageURL  string         `json:"image_url" gorm:"not null"`
	UploadBy  int64          `json:"upload_by" gorm:"not null"`
	Uploader  *User          `json:"uploader,omitempty" gorm:"foreignKey:UploadBy"`
	Note      string         `json:"note,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}
