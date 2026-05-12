package usecase

import (
	"context"
	"zaza/internal/domain/entity"

	"github.com/google/uuid"
)

// ============================================================
// RESPONSE DTOs
// ============================================================

type NotificationListResponse struct {
	Notifications []entity.Notification `json:"notifications"`
	Total         int64                 `json:"total"`
}

type UnreadCountResponse struct {
	Count int64 `json:"count"`
}

type OrderNotificationListResponse struct {
	Notifications []entity.OrderNotification `json:"notifications"`
	Total         int64                      `json:"total"`
}

type RefundNotificationData struct {
	UserName    string `json:"user_name"`
	OrderNumber string `json:"order_number"`
	OrderTotal  string `json:"order_total"`
	TaxAmount   string `json:"tax_amount"`
	AdminFee    string `json:"admin_fee"`
	NetRefund   string `json:"net_refund"`
}

// ============================================================
// USECASE INTERFACE
// ============================================================

type NotificationUsecase interface {
	GetNotifications(ctx context.Context, userID int64, page, limit int) (*NotificationListResponse, error)
	MarkAsRead(ctx context.Context, notifID, userID int64) error
	MarkAllAsRead(ctx context.Context, userID int64) error
	GetUnreadCount(ctx context.Context, userID int64) (*UnreadCountResponse, error)
	CreateNotification(ctx context.Context, n *entity.Notification) error

	// OrderNotification (New ZAZA Feature)
	NotifyOrderStatus(ctx context.Context, userID, orderID int64, status entity.NotificationStatus, customResi string) error
	GetOrderNotifications(ctx context.Context, userID int64, page, limit int) (*OrderNotificationListResponse, error)
	MarkOrderAsRead(ctx context.Context, notifID uuid.UUID, userID int64) error
	MarkOrderAllAsRead(ctx context.Context, userID int64) error
	GetOrderUnreadCount(ctx context.Context, userID int64) (*UnreadCountResponse, error)
	NotifyRefundSuccess(ctx context.Context, userID int64, data RefundNotificationData) error

	// Web Push
	SubscribePush(ctx context.Context, userID int64, sub *entity.PushSubscription) error
	UnsubscribePush(ctx context.Context, endpoint string) error
}
