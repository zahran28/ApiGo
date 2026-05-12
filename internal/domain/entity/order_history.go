package entity

import (
	"time"

	"gorm.io/gorm"
)

// OrderStatusHistory tracks the lifecycle of an order
type OrderStatusHistory struct {
	ID          int64          `json:"id" gorm:"primaryKey"`
	OrderID     int64          `json:"order_id" gorm:"index;not null"`
	Status      string         `json:"status" gorm:"not null"`
	Action      string         `json:"action"` // e.g., "REASSIGN", "TIMEOUT"
	Description string         `json:"description"`
	ActorID     *int64         `json:"actor_id,omitempty" gorm:"index"`
	Actor       *User          `json:"actor,omitempty" gorm:"foreignKey:ActorID"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

