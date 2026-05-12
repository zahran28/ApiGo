package entity

import (
	"time"

	"gorm.io/gorm"
)

// SupportMessage merepresentasikan pesan bantuan dari guest atau user.
type SupportMessage struct {
	ID        int64          `json:"id" gorm:"primaryKey"`
	Name      string         `json:"name"`
	Email     string         `json:"email"`
	Phone     string         `json:"phone"`
	Subject   string         `json:"subject"`
	Message   string         `json:"message"`
	UserID    *int64         `json:"user_id,omitempty"` // Null jika guest
	Status    string         `json:"status" gorm:"default:'PENDING'"` // PENDING, CLAIMED, RESOLVED
	ClaimedBy *int64         `json:"claimed_by,omitempty"`
	ClaimedAt *time.Time      `json:"claimed_at,omitempty"`
	RepliedViaEmail bool     `json:"replied_via_email" gorm:"default:false"`
	RepliedViaWA    bool     `json:"replied_via_wa" gorm:"default:false"`
	InternalNotes   string   `json:"internal_notes" gorm:"type:text"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}
