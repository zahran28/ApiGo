package repository

import (
	"context"
	"time"

	"zaza/internal/domain/entity"
	"gorm.io/gorm"
)

// OrderRepository defines the contract for Order-related database operations.
type OrderRepository interface {
	// Create persists a new order and its items within a transaction
	Create(ctx context.Context, order *entity.Order) error
	
	FindByID(ctx context.Context, id int64) (*entity.Order, error)
	FindByIDs(ctx context.Context, ids []int64) ([]entity.Order, error)
	FindByUserID(ctx context.Context, userID int64, limit, offset int) ([]entity.Order, int64, error)
	
	UpdateStatus(ctx context.Context, orderID int64, param UpdateOrderStatusParam) error
	
	CreateHistory(ctx context.Context, history *entity.OrderStatusHistory) error
	FindHistoriesByOrderID(ctx context.Context, orderID int64) ([]entity.OrderStatusHistory, error)
	FindByOrderNumber(ctx context.Context, orderNumber string) (*entity.Order, error)
	FindDeliveryOrdersPastEstimate(ctx context.Context, currentTime time.Time) ([]entity.Order, error)

	// Transaction support wrapper if business logic requires multiple atomic Repo calls
	WithTx(ctx context.Context, fn func(txRepo OrderRepository) error) error
	GetDB() *gorm.DB

	// Admin
	// FindAll returns all orders across all users with optional status filter.
	FindAll(ctx context.Context, status string, limit, offset int) ([]entity.Order, int64, error)
	// UpdateWaybill updates order status and waybill/resi ID in a single query.
	UpdateWaybill(ctx context.Context, orderID int64, status, waybillID string) error

	// GetDashboardStats calculates total orders, revenue, and pending counts.
	GetDashboardStats(ctx context.Context) (totalOrders int64, revenue float64, pendingOrders int64, err error)
}

type UpdateOrderStatusParam struct {
	Status              string
	PaymentMethod       string
	MidtransPaymentType string
	MidtransURL         string
}
