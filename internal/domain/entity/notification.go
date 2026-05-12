package entity

import (
	"encoding/json"
	"time"
)

// NotificationType mendefinisikan jenis notifikasi.
type NotificationType string

const (
	NotificationTypeOrderUpdate    NotificationType = "order_update"
	NotificationTypePromo          NotificationType = "promo"
	NotificationTypeReviewReminder NotificationType = "review_reminder"
	NotificationTypeSystem         NotificationType = "system"
)

// Notification merepresentasikan entitas notifikasi user.
type Notification struct {
	ID        int64            `json:"id" gorm:"primaryKey"`
	UserID    int64            `json:"user_id" gorm:"index"`
	Type      NotificationType `json:"type"`
	Title     string           `json:"title"`
	Message   string           `json:"message"`
	IsRead    bool             `json:"is_read" gorm:"default:false"`
	Metadata  json.RawMessage  `json:"metadata,omitempty" gorm:"type:jsonb"`
	CreatedAt time.Time        `json:"created_at"`
}
