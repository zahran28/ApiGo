package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"

	"github.com/google/uuid"
)

type notificationRepository struct {
	db *sql.DB
}

// NewNotificationRepository membuat instance baru notificationRepository dengan PostgreSQL.
func NewNotificationRepository(database *sql.DB) repository.NotificationRepository {
	return &notificationRepository{db: database}
}

func (r *notificationRepository) Create(ctx context.Context, n *entity.Notification) error {
	metaJSON, _ := json.Marshal(n.Metadata)
	query := `
		INSERT INTO notifications (user_id, type, title, message, is_read, metadata)
		VALUES ($1, $2::notification_type, $3, $4, FALSE, $5)
		RETURNING id, created_at
	`
	return r.db.QueryRowContext(ctx, query, n.UserID, n.Type, n.Title, n.Message, metaJSON).
		Scan(&n.ID, &n.CreatedAt)
}

func (r *notificationRepository) GetByUserID(ctx context.Context, userID int64, page, limit int) ([]entity.Notification, int64, error) {
	offset := (page - 1) * limit

	var total int64
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM notifications WHERE user_id = $1`, userID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("notificationRepository.CountAll: %w", err)
	}

	query := `
		SELECT id, user_id, type, title, message, is_read, metadata, created_at
		FROM notifications WHERE user_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3
	`
	rows, err := r.db.QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("notificationRepository.GetByUserID: %w", err)
	}
	defer rows.Close()

	var notifs []entity.Notification
	for rows.Next() {
		var n entity.Notification
		var meta sql.NullString
		if err := rows.Scan(&n.ID, &n.UserID, &n.Type, &n.Title, &n.Message, &n.IsRead, &meta, &n.CreatedAt); err != nil {
			return nil, 0, err
		}
		if meta.Valid {
			n.Metadata = json.RawMessage(meta.String)
		}
		notifs = append(notifs, n)
	}
	return notifs, total, rows.Err()
}

func (r *notificationRepository) MarkAsRead(ctx context.Context, notifID, userID int64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE notifications SET is_read = TRUE WHERE id = $1 AND user_id = $2`,
		notifID, userID,
	)
	return err
}

func (r *notificationRepository) MarkAllAsRead(ctx context.Context, userID int64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE notifications SET is_read = TRUE WHERE user_id = $1 AND is_read = FALSE`,
		userID,
	)
	return err
}

func (r *notificationRepository) CountUnread(ctx context.Context, userID int64) (int64, error) {
	var count int64
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND is_read = FALSE`,
		userID,
	).Scan(&count)
	return count, err
}

// OrderNotification Implementation

func (r *notificationRepository) CreateOrderNotification(ctx context.Context, n *entity.OrderNotification) error {
	query := `
		INSERT INTO order_notifications (user_id, order_id, type, title, message, is_read)
		VALUES ($1, $2, $3, $4, $5, FALSE)
		RETURNING id, created_at
	`
	return r.db.QueryRowContext(ctx, query, n.UserID, n.OrderID, n.Type, n.Title, n.Message).
		Scan(&n.ID, &n.CreatedAt)
}

func (r *notificationRepository) GetOrderNotifications(ctx context.Context, userID int64, page, limit int) ([]entity.OrderNotification, int64, error) {
	offset := (page - 1) * limit

	var total int64
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM order_notifications WHERE user_id = $1`, userID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("notificationRepository.CountAllOrder: %w", err)
	}

	query := `
		SELECT id, user_id, order_id, type, title, message, is_read, created_at
		FROM order_notifications WHERE user_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3
	`
	rows, err := r.db.QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("notificationRepository.GetOrderNotifications: %w", err)
	}
	defer rows.Close()

	var notifs []entity.OrderNotification
	for rows.Next() {
		var n entity.OrderNotification
		if err := rows.Scan(&n.ID, &n.UserID, &n.OrderID, &n.Type, &n.Title, &n.Message, &n.IsRead, &n.CreatedAt); err != nil {
			return nil, 0, err
		}
		notifs = append(notifs, n)
	}
	return notifs, total, rows.Err()
}

func (r *notificationRepository) MarkOrderAsRead(ctx context.Context, notifID uuid.UUID, userID int64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE order_notifications SET is_read = TRUE WHERE id = $1 AND user_id = $2`,
		notifID, userID,
	)
	return err
}

func (r *notificationRepository) MarkAllOrderAsRead(ctx context.Context, userID int64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE order_notifications SET is_read = TRUE WHERE user_id = $1 AND is_read = FALSE`,
		userID,
	)
	return err
}

func (r *notificationRepository) CountUnreadOrder(ctx context.Context, userID int64) (int64, error) {
	var count int64
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM order_notifications WHERE user_id = $1 AND is_read = FALSE`,
		userID,
	).Scan(&count)
	return count, err
}
