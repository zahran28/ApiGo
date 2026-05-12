package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	"zaza/internal/domain/usecase"
	"zaza/internal/infrastructure/notification"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/mailer"
	"zaza/internal/pkg/notifier"
	"zaza/internal/pkg/worker"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const unreadCacheTTL = 5 * time.Minute

type notificationUsecase struct {
	repo      repository.NotificationRepository
	authRepo  repository.AuthRepository
	rdb       *redis.Client
	mailer    mailer.EmailSender
	orderRepo repository.OrderRepository
	sseHub    *notification.Hub
	pushSvc   *notification.WebPushService
	pushRepo  repository.PushRepository
}

// NewNotificationUsecase membuat instance baru notificationUsecase dengan tambahan SSE dan Mailer.
func NewNotificationUsecase(
	repo repository.NotificationRepository,
	authRepo repository.AuthRepository,
	rdb *redis.Client,
	mailer mailer.EmailSender,
	orderRepo repository.OrderRepository,
	sseHub *notification.Hub,
	pushSvc *notification.WebPushService,
	pushRepo repository.PushRepository,
) usecase.NotificationUsecase {
	return &notificationUsecase{
		repo:      repo,
		authRepo:  authRepo,
		rdb:       rdb,
		mailer:    mailer,
		orderRepo: orderRepo,
		sseHub:    sseHub,
		pushSvc:   pushSvc,
		pushRepo:  pushRepo,
	}
}

// Send implementasi notifier.Service — dipanggil oleh modul lain (order, payment, dll).
func (u *notificationUsecase) Send(ctx context.Context, userID int64, notifType notifier.Type, title, message string, metadata map[string]any) error {
	metaJSON, _ := json.Marshal(metadata)
	n := &entity.Notification{
		UserID:   userID,
		Type:     entity.NotificationType(notifType),
		Title:    title,
		Message:  message,
		Metadata: metaJSON,
	}
	if err := u.repo.Create(ctx, n); err != nil {
		return fmt.Errorf("notificationUsecase.Send: %w", err)
	}
	// Invalidate unread count cache
	u.rdb.Del(ctx, u.unreadCacheKey(userID))
	return nil
}

func (u *notificationUsecase) GetNotifications(ctx context.Context, userID int64, page, limit int) (*usecase.NotificationListResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 50 {
		limit = 20
	}

	notifs, total, err := u.repo.GetByUserID(ctx, userID, page, limit)
	if err != nil {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "gagal mengambil notifikasi")
	}

	return &usecase.NotificationListResponse{
		Notifications: notifs,
		Total:         total,
	}, nil
}

func (u *notificationUsecase) MarkAsRead(ctx context.Context, notifID, userID int64) error {
	if err := u.repo.MarkAsRead(ctx, notifID, userID); err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "gagal menandai notifikasi sebagai terbaca")
	}
	u.rdb.Del(ctx, u.unreadCacheKey(userID))
	return nil
}

func (u *notificationUsecase) MarkAllAsRead(ctx context.Context, userID int64) error {
	if err := u.repo.MarkAllAsRead(ctx, userID); err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "gagal menandai semua notifikasi sebagai terbaca")
	}
	u.rdb.Del(ctx, u.unreadCacheKey(userID))
	return nil
}

func (u *notificationUsecase) GetUnreadCount(ctx context.Context, userID int64) (*usecase.UnreadCountResponse, error) {
	cacheKey := u.unreadCacheKey(userID)

	cached, err := u.rdb.Get(ctx, cacheKey).Int64()
	if err == nil {
		return &usecase.UnreadCountResponse{Count: cached}, nil
	}

	count, err := u.repo.CountUnread(ctx, userID)
	if err != nil {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "gagal menghitung notifikasi unread")
	}

	u.rdb.Set(ctx, cacheKey, count, unreadCacheTTL)
	return &usecase.UnreadCountResponse{Count: count}, nil
}

func (u *notificationUsecase) CreateNotification(ctx context.Context, n *entity.Notification) error {
	if err := u.repo.Create(ctx, n); err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "gagal membuat notifikasi")
	}
	u.rdb.Del(ctx, u.unreadCacheKey(n.UserID))
	return nil
}

// OrderNotification Implementation (New ZAZA Feature)

func (u *notificationUsecase) NotifyOrderStatus(ctx context.Context, userID, orderID int64, status entity.NotificationStatus, customResi string) error {
	config, ok := entity.StatusMessages[status]
	if !ok {
		return fmt.Errorf("invalid notification status: %s", status)
	}

	message := config.Message
	if status == entity.StatusDelivery && customResi != "" {
		message = fmt.Sprintf(config.Message, customResi)
	}

	n := &entity.OrderNotification{
		ID:        uuid.New(),
		UserID:    userID,
		OrderID:   orderID,
		Type:      status,
		Title:     config.Title,
		Message:   message,
	}

	// 1. Save to DB
	if err := u.repo.CreateOrderNotification(ctx, n); err != nil {
		return fmt.Errorf("failed to create order notification: %w", err)
	}

	// 2. Broadcast via SSE (Real-time)
	u.sseHub.Broadcast(userID, notification.SSEEvent{
		Type:    "new_notification",
		Payload: n,
	})

	// 2.5 Broadcast via Web Push (Browser Background)
	go func() {
		_ = u.pushSvc.SendPush(context.Background(), userID, config.Title, message, map[string]interface{}{
			"order_id": orderID,
			"type":     status,
		})
	}()

	// 3. Send Email via Queue (Reliable)
	task := worker.EmailTask{
		Type:    worker.TaskSendOrderUpdate,
		ToEmail: "", // Will be filled below
		Title:   config.Title,
		Content: message,
		Status:  strings.ToUpper(string(status)),
	}

	go func() {
		bgCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		user, err := u.authRepo.GetByID(bgCtx, userID)
		if err != nil || user == nil {
			return
		}

		// Fetch Order for email context
		order, err := u.orderRepo.FindByID(bgCtx, orderID)
		if err != nil || order == nil {
			return
		}

		task.ToEmail = user.Email
		task.Order = order
		data, _ := json.Marshal(task)
		_ = u.rdb.RPush(context.Background(), worker.EmailQueueKey, data).Err()
	}()

	return nil
}

func (u *notificationUsecase) GetOrderNotifications(ctx context.Context, userID int64, page, limit int) (*usecase.OrderNotificationListResponse, error) {
	if page < 1 { page = 1 }
	if limit < 1 { limit = 20 }

	notifs, total, err := u.repo.GetOrderNotifications(ctx, userID, page, limit)
	if err != nil {
		return nil, err
	}

	return &usecase.OrderNotificationListResponse{
		Notifications: notifs,
		Total:         total,
	}, nil
}

func (u *notificationUsecase) MarkOrderAsRead(ctx context.Context, notifID uuid.UUID, userID int64) error {
	return u.repo.MarkOrderAsRead(ctx, notifID, userID)
}

func (u *notificationUsecase) MarkOrderAllAsRead(ctx context.Context, userID int64) error {
	return u.repo.MarkAllOrderAsRead(ctx, userID)
}

func (u *notificationUsecase) GetOrderUnreadCount(ctx context.Context, userID int64) (*usecase.UnreadCountResponse, error) {
	count, err := u.repo.CountUnreadOrder(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &usecase.UnreadCountResponse{Count: count}, nil
}

// ServeSSE handles the streaming connection for a user.
func (u *notificationUsecase) ServeSSE(w http.ResponseWriter, r *http.Request, userID int64) {
	u.sseHub.ServeHTTP(w, r, userID)
}

func (u *notificationUsecase) NotifyRefundSuccess(ctx context.Context, userID int64, data usecase.RefundNotificationData) error {
	// 1. Create In-App Notification
	message := fmt.Sprintf("Refund untuk pesanan #%s senilai IDR %s telah berhasil.", data.OrderNumber, data.NetRefund)
	n := &entity.Notification{
		UserID: userID,
		Type:   "refund_success",
		Title:  "Refund Berhasil",
		Message: message,
	}
	_ = u.repo.Create(ctx, n)
	u.rdb.Del(ctx, u.unreadCacheKey(userID))

	// 2. Broadcast via SSE
	u.sseHub.Broadcast(userID, notification.SSEEvent{
		Type: "new_notification",
		Payload: n,
	})

	// 3. Send Email via Queue (Reliable)
	go func() {
		user, err := u.authRepo.GetByID(context.Background(), userID)
		if err != nil || user == nil {
			return
		}

		task := worker.EmailTask{
			Type:    worker.TaskSendRefundSuccess,
			ToEmail: user.Email,
			RefundData: &mailer.RefundEmailData{
				UserName:    data.UserName,
				OrderNumber: data.OrderNumber,
				OrderTotal:  data.OrderTotal,
				TaxAmount:   data.TaxAmount,
				AdminFee:    data.AdminFee,
				NetRefund:   data.NetRefund,
			},
		}

		payload, _ := json.Marshal(task)
		_ = u.rdb.RPush(context.Background(), worker.EmailQueueKey, payload).Err()
	}()

	return nil
}

func (u *notificationUsecase) unreadCacheKey(userID int64) string {
	return fmt.Sprintf("notif:unread:%d", userID)
}

func (u *notificationUsecase) SubscribePush(ctx context.Context, userID int64, sub *entity.PushSubscription) error {
	sub.UserID = userID
	return u.pushRepo.Subscribe(ctx, sub)
}

func (u *notificationUsecase) UnsubscribePush(ctx context.Context, endpoint string) error {
	return u.pushRepo.Unsubscribe(ctx, endpoint)
}
