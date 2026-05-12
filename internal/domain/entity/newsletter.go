package entity

import (
	"time"
)

type NewsletterSubscriber struct {
	ID                int64      `json:"id" gorm:"primaryKey"`
	Email             string     `json:"email" gorm:"uniqueIndex;not null"`
	VerificationToken string     `json:"-"`
	IsVerified        bool       `json:"is_verified" gorm:"default:false"`
	SubscribedAt      time.Time  `json:"subscribed_at" gorm:"default:CURRENT_TIMESTAMP"`
	VerifiedAt        *time.Time `json:"verified_at,omitempty"`
	UnsubscribedAt    *time.Time `json:"unsubscribed_at,omitempty"`
	IsActive          bool       `json:"is_active" gorm:"default:true"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}
