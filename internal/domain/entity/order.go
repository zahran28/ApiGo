package entity

import (
	"time"

	"gorm.io/gorm"
)

// Order status constants
const (
	OrderStatusPending        = "PENDING"
	OrderStatusOrder          = "ORDER"
	OrderStatusPacking        = "PACKING"
	OrderStatusReadyForPickup = "READY_FOR_PICKUP"
	OrderStatusDelivery       = "DELIVERY"
	OrderStatusDone           = "DONE"
	OrderStatusCanceled       = "CANCELED"
	OrderStatusRefunded       = "REFUNDED"

	// Logistic Workflow statuses
	OrderStatusPicking      = "PICKING"
	OrderStatusReadyToPack  = "READY_TO_PACK"
	OrderStatusInDelivery   = "IN_DELIVERY"
)

// Order represents an e-commerce order
type Order struct {
	ID                  int64          `json:"id" gorm:"primaryKey"`
	OrderNumber         string         `json:"order_number" gorm:"uniqueIndex;not null"`
	UserID              int64          `json:"user_id" gorm:"index;not null"`
	AddressID           int64          `json:"address_id" gorm:"not null"`
	Address             *Address       `json:"address,omitempty" gorm:"foreignKey:AddressID"`
	User                *User          `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Status              string         `json:"status" gorm:"index;not null;default:'PENDING'"`
	ShippingCost        float64        `json:"shipping_cost" gorm:"not null;default:0"`
	ShippingService     string         `json:"shipping_service"`
	CourierCompany      string         `json:"courier_company"`       // e.g. "jne", "sicepat"
	CourierType         string         `json:"courier_type"`          // e.g. "reg", "oke"
	TotalAmount         float64        `json:"total_amount" gorm:"not null;default:0"` // total items price
	DiscountAmount      float64        `json:"discount_amount" gorm:"not null;default:0"` // from voucher
	TotalTaxAmount      float64        `json:"total_tax_amount" gorm:"not null;default:0"` // total tax of all items
	GrandTotal          float64        `json:"grand_total" gorm:"not null;default:0"`  // items - discount + tax + shipping
	VoucherCode         *string        `json:"voucher_code,omitempty"`
	MidtransToken       string         `json:"midtrans_token"`                           // for SNAP UI (optional if using Core API purely)
	MidtransURL         string         `json:"midtrans_url"`
	MidtransPaymentType string         `json:"midtrans_payment_type"`
	PaymentMethod       string         `json:"payment_method"`
	IdempotencyKey      string         `json:"idempotency_key" gorm:"uniqueIndex"`
	BiteshipOrderID     string         `json:"biteship_order_id"`     // Biteship order reference
	TrackingID          string         `json:"tracking_id"`           // Courier tracking number
	WaybillID           string         `json:"waybill_id"`            // Waybill/resi number
	CartSessionID       string         `json:"cart_session_id"`       // Original session ID for cart cleanup
	TotalWeight         int            `json:"total_weight"`          // Total weight in grams (including packaging)
	ToteID              string         `json:"tote_id,omitempty"`     // For Bin/Tote mapping
	AffiliateCode       string         `json:"affiliate_code,omitempty" gorm:"index"`
	
	// Audit & Fulfillment Tracking
	PackedBy        *int64     `json:"packed_by,omitempty"`
	PackedByUser    *User      `json:"packed_by_user,omitempty" gorm:"foreignKey:PackedBy"`
	PackedAt        *time.Time `json:"packed_at,omitempty"`
	LabelPrintedAt  *time.Time `json:"label_printed_at,omitempty"`
	DispatchedBy    *int64     `json:"dispatched_by,omitempty"`
	DispatchedByUser *User     `json:"dispatched_by_user,omitempty" gorm:"foreignKey:DispatchedBy"`
	DispatchedAt    *time.Time `json:"dispatched_at,omitempty"`

	// Logistic Workflow Fields
	IsLocked              bool       `json:"is_locked" gorm:"default:false"`
	IsShippingLabelCreated bool      `json:"is_shipping_label_created" gorm:"default:false"`
	ShippingLabelURL      string     `json:"shipping_label_url,omitempty"`
	PickingStaffID        *int64     `json:"picking_staff_id,omitempty"`
	PickingStaffUser      *User      `json:"picking_staff_user,omitempty" gorm:"foreignKey:PickingStaffID"`
	VerifiedAt            *time.Time `json:"verified_at,omitempty"`
	VerifiedBy            *int64     `json:"verified_by,omitempty"`
	AssignedAt            *time.Time `json:"assigned_at,omitempty"`
	AssignmentExpiresAt   *time.Time `json:"assignment_expires_at,omitempty"`
	PickingStartedAt      *time.Time `json:"picking_started_at,omitempty"`
	PickingStartedBy      *int64     `json:"picking_started_by,omitempty"`
	PickingStartedByUser  *User      `json:"picking_started_by_user,omitempty" gorm:"foreignKey:PickingStartedBy"`
	PackingStartedAt      *time.Time `json:"packing_started_at,omitempty"`
	PackingStartedBy      *int64     `json:"packing_started_by,omitempty"`
	PackingStartedByUser  *User      `json:"packing_started_by_user,omitempty" gorm:"foreignKey:PackingStartedBy"`

	Items               []OrderItem    `json:"items" gorm:"foreignKey:OrderID"`
	EstimatedDeliveryAt *time.Time     `json:"estimated_delivery_at"` // Set after shipping confirmed
	CreatedAt           time.Time      `json:"created_at"`
	UpdatedAt           time.Time      `json:"updated_at"`
	DeletedAt           gorm.DeletedAt `json:"-" gorm:"index"`
}

// OrderItem represents a product within an order
type OrderItem struct {
	ID           int64          `json:"id" gorm:"primaryKey"`
	OrderID      int64          `json:"order_id" gorm:"index;not null"`
	ProductID    string         `json:"product_id" gorm:"index;not null"`
	ProductName  string         `json:"product_name" gorm:"not null"`
	ProductPrice float64        `json:"product_price" gorm:"not null"`
	Size         string         `json:"size" gorm:"default:''"`
	Quantity     int            `json:"quantity" gorm:"not null;default:1"`
	Subtotal     float64        `json:"subtotal" gorm:"not null"` // price * quantity
	TaxAmount    float64        `json:"tax_amount" gorm:"not null;default:0"`
	TaxSnapshot  []byte         `json:"tax_snapshot,omitempty" gorm:"type:jsonb"`
	IsPicked     bool           `json:"is_picked" gorm:"default:false"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}
