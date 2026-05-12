package repository

import (
	"context"
	"zaza/internal/domain/entity"

	"github.com/google/uuid"
)

// NotificationRepository menyediakan kontrak akses data untuk notifikasi.
type NotificationRepository interface {
	Create(ctx context.Context, n *entity.Notification) error
	GetByUserID(ctx context.Context, userID int64, page, limit int) ([]entity.Notification, int64, error)
	MarkAsRead(ctx context.Context, notifID, userID int64) error
	MarkAllAsRead(ctx context.Context, userID int64) error
	CountUnread(ctx context.Context, userID int64) (int64, error)
	
	// OrderNotification (UUID based)
	CreateOrderNotification(ctx context.Context, n *entity.OrderNotification) error
	GetOrderNotifications(ctx context.Context, userID int64, page, limit int) ([]entity.OrderNotification, int64, error)
	MarkOrderAsRead(ctx context.Context, notifID uuid.UUID, userID int64) error
	MarkAllOrderAsRead(ctx context.Context, userID int64) error
	CountUnreadOrder(ctx context.Context, userID int64) (int64, error)
}
