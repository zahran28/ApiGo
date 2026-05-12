// Package notifier provides the shared notification interface.
// It is defined here to avoid circular imports when other usecases (e.g. order) need to send notifications.
package notifier

import "context"

// Type represents a notification category.
type Type string

const (
	TypeOrderUpdate     Type = "order_update"
	TypePromo           Type = "promo"
	TypeReviewReminder  Type = "review_reminder"
	TypeSystem          Type = "system"
)

// Service defines the contract for creating notifications.
// Inject this interface into other usecases that need to trigger notifications.
type Service interface {
	// Send creates a new notification for a user.
	Send(ctx context.Context, userID int64, notifType Type, title, message string, metadata map[string]any) error
}
