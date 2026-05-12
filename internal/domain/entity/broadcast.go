package entity

import (
	"time"

	"github.com/google/uuid"
)

type BroadcastType string

const (
	BroadcastTypeDiscount   BroadcastType = "discount"
	BroadcastTypeNewArrival BroadcastType = "new_arrival"
	BroadcastTypeEvent       BroadcastType = "event"
	BroadcastTypeGeneral     BroadcastType = "general"
)

type TargetAudience string

const (
	TargetAudienceAll     TargetAudience = "all"
	TargetAudienceSegment TargetAudience = "segment"
)

type BroadcastStatus string

const (
	BroadcastStatusDraft   BroadcastStatus = "draft"
	BroadcastStatusSending BroadcastStatus = "sending"
	BroadcastStatusSent    BroadcastStatus = "sent"
	BroadcastStatusFailed  BroadcastStatus = "failed"
)

type RecipientStatus string

const (
	RecipientStatusPending RecipientStatus = "pending"
	RecipientStatusSent    RecipientStatus = "sent"
	RecipientStatusFailed  RecipientStatus = "failed"
)

type BroadcastCampaign struct {
	ID             uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Title          string         `json:"title" gorm:"not null"`
	Message        string         `json:"message" gorm:"not null"`
	Type           BroadcastType  `json:"type" gorm:"type:broadcast_type;default:'general'"`
	TargetAudience TargetAudience `json:"target_audience" gorm:"type:target_audience;default:'all'"`
	SegmentFilter  []byte         `json:"segment_filter" gorm:"type:jsonb"`
	Status         BroadcastStatus `json:"status" gorm:"type:broadcast_status;default:'draft'"`
	TotalTarget    int            `json:"total_target" gorm:"default:0"`
	TotalSent      int            `json:"total_sent" gorm:"default:0"`
	TotalFailed    int            `json:"total_failed" gorm:"default:0"`
	SentAt         *time.Time     `json:"sent_at"`
	TemplateID     *uuid.UUID     `json:"template_id" gorm:"type:uuid"`
	IsHTML         bool           `json:"is_html" gorm:"default:false"`
	CreatedBy      int64          `json:"created_by"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
}

type BroadcastRecipient struct {
	ID           uuid.UUID       `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	CampaignID   uuid.UUID       `json:"campaign_id" gorm:"type:uuid;not null"`
	UserID       *int64          `json:"user_id"`
	Email        string          `json:"email"`
	Status       RecipientStatus `json:"status" gorm:"type:recipient_status;default:'pending'"`
	SentAt       *time.Time      `json:"sent_at"`
	ErrorMessage string          `json:"error_message"`
}
