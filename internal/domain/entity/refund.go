package entity

import (
	"time"

	"github.com/google/uuid"
)

type RefundReasonCategory string

const (
	RefundReasonWrongItem    RefundReasonCategory = "wrong_item"
	RefundReasonCancelOrder  RefundReasonCategory = "cancel_order"
	RefundReasonDuplicate    RefundReasonCategory = "duplicate"
	RefundReasonOther        RefundReasonCategory = "other"
)

type RefundStatus string

const (
	RefundStatusPending    RefundStatus = "pending"
	RefundStatusProcessing RefundStatus = "processing"
	RefundStatusApproved   RefundStatus = "approved"
	RefundStatusRejected   RefundStatus = "rejected"
	RefundStatusProcessed  RefundStatus = "processed"
)

type RefundRequest struct {
	ID                uuid.UUID             `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	OrderID           int64                 `json:"order_id" gorm:"uniqueIndex;not null"`
	UserID            int64                 `json:"user_id" gorm:"not null"`
	Reason            string                `json:"reason" gorm:"not null"`
	ReasonCategory    RefundReasonCategory  `json:"reason_category" gorm:"type:refund_reason_category;not null"`
	Status            RefundStatus          `json:"status" gorm:"type:refund_status;not null;default:'pending'"`
	RefundAmount      float64               `json:"refund_amount" gorm:"not null"`
	AdminFee          float64               `json:"admin_fee" gorm:"not null"`
	NetRefundAmount   float64               `json:"net_refund_amount" gorm:"not null"`
	RefundMethod      string                `json:"refund_method" gorm:"not null"`
	MidtransRefundID  string                `json:"midtrans_refund_id"`
	AdminNote         string                `json:"admin_note"`
	ProcessedBy       *int64                `json:"processed_by"`
	ProcessedAt       *time.Time            `json:"processed_at"`
	CreatedAt         time.Time             `json:"created_at"`
	UpdatedAt         time.Time             `json:"updated_at"`

	// Relations
	Order *Order `json:"order,omitempty" gorm:"foreignKey:OrderID"`
	User  *User  `json:"user,omitempty" gorm:"foreignKey:UserID"`
}
