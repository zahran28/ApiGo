package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	"zaza/internal/pkg/apperror"
)

type orderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) repository.OrderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) Create(ctx context.Context, order *entity.Order) error {
	return r.db.WithContext(ctx).Create(order).Error
}

func (r *orderRepository) FindByID(ctx context.Context, id int64) (*entity.Order, error) {
	var order entity.Order
	if err := r.db.WithContext(ctx).Preload("Items").Preload("Address").Preload("User").
		Preload("PickingStaffUser").Preload("PickingStartedByUser").
		Preload("PackingStartedByUser").Preload("PackedByUser").Preload("DispatchedByUser").
		First(&order, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperror.ErrNotFound
		}
		return nil, err
	}
	return &order, nil
}

func (r *orderRepository) FindByIDs(ctx context.Context, ids []int64) ([]entity.Order, error) {
	var orders []entity.Order
	if err := r.db.WithContext(ctx).Preload("Items").Preload("Address").Preload("User").Where("id IN ?", ids).Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}

func (r *orderRepository) FindByUserID(ctx context.Context, userID int64, limit, offset int) ([]entity.Order, int64, error) {
	var orders []entity.Order
	var total int64

	baseQ := r.db.WithContext(ctx).Model(&entity.Order{}).Where("user_id = ? AND UPPER(status) != UPPER(?)", userID, entity.OrderStatusRefunded)
	if err := baseQ.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	q := baseQ.Preload("Items").Order("created_at DESC")
	if limit > 0 {
		q = q.Limit(limit).Offset(offset)
	}
	if err := q.Find(&orders).Error; err != nil {
		return nil, 0, err
	}
	return orders, total, nil
}

func (r *orderRepository) UpdateStatus(ctx context.Context, orderID int64, param repository.UpdateOrderStatusParam) error {
	updates := map[string]interface{}{
		"status": param.Status,
	}
	if param.PaymentMethod != "" {
		updates["payment_method"] = param.PaymentMethod
	}
	if param.MidtransPaymentType != "" {
		updates["midtrans_payment_type"] = param.MidtransPaymentType
	}
	if param.MidtransURL != "" {
		updates["midtrans_url"] = param.MidtransURL
	}

	return r.db.WithContext(ctx).Model(&entity.Order{}).Where("id = ?", orderID).Updates(updates).Error
}

func (r *orderRepository) CreateHistory(ctx context.Context, history *entity.OrderStatusHistory) error {
	return r.db.WithContext(ctx).Create(history).Error
}

func (r *orderRepository) FindHistoriesByOrderID(ctx context.Context, orderID int64) ([]entity.OrderStatusHistory, error) {
	var histories []entity.OrderStatusHistory
	if err := r.db.WithContext(ctx).Preload("Actor").Where("order_id = ?", orderID).Order("created_at ASC").Find(&histories).Error; err != nil {
		return nil, err
	}
	return histories, nil
}

func (r *orderRepository) FindByOrderNumber(ctx context.Context, orderNumber string) (*entity.Order, error) {
	var order entity.Order
	if err := r.db.WithContext(ctx).Preload("Items").Preload("Address").Preload("User").
		Preload("PickingStaffUser").Preload("PickingStartedByUser").
		Preload("PackingStartedByUser").Preload("PackedByUser").Preload("DispatchedByUser").
		Where("order_number = ?", orderNumber).First(&order).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &order, nil
}

func (r *orderRepository) FindDeliveryOrdersPastEstimate(ctx context.Context, currentTime time.Time) ([]entity.Order, error) {
	var orders []entity.Order
	if err := r.db.WithContext(ctx).Preload("Items").Preload("Address").Where("status = ? AND estimated_delivery_at < ?", entity.OrderStatusDelivery, currentTime).Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}

// WithTx executes the provided function within a database transaction.
func (r *orderRepository) WithTx(ctx context.Context, fn func(txRepo repository.OrderRepository) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txRepo := &orderRepository{db: tx}
		return fn(txRepo)
	})
}
func (r *orderRepository) GetDB() *gorm.DB {
	return r.db
}

// FindAll returns all orders (any user) with optional status filter, for admin use.
func (r *orderRepository) FindAll(ctx context.Context, status string, limit, offset int) ([]entity.Order, int64, error) {
	var orders []entity.Order
	var total int64

	q := r.db.WithContext(ctx).Model(&entity.Order{})
	if status != "" && status != "ALL" {
		params := strings.Split(status, ",")
		if len(params) > 1 {
			var upperParams []string
			for _, p := range params {
				upperParams = append(upperParams, strings.ToUpper(strings.TrimSpace(p)))
			}
			q = q.Where("UPPER(status) IN ?", upperParams)
		} else {
			q = q.Where("UPPER(status) = UPPER(?)", strings.TrimSpace(status))
		}
	}
	if err := q.Count(&total).Error; err != nil {
		fmt.Printf("ERROR in FindAll Count query: %v\n", err)
		return nil, 0, err
	}
	if limit <= 0 {
		limit = 50
	}
	if err := q.Preload("Items").Preload("Address").Preload("User").
		Preload("PickingStaffUser").Preload("PickingStartedByUser").
		Preload("PackingStartedByUser").Preload("PackedByUser").Preload("DispatchedByUser").
		Order("created_at DESC").
		Limit(limit).Offset(offset).
		Find(&orders).Error; err != nil {
		fmt.Printf("ERROR in FindAll query: %v\n", err)
		return nil, 0, err
	}
	return orders, total, nil
}

// UpdateWaybill updates order status and waybill ID in one query.
func (r *orderRepository) UpdateWaybill(ctx context.Context, orderID int64, status, waybillID string) error {
	updates := map[string]interface{}{
		"status": status,
	}
	if waybillID != "" {
		updates["waybill_id"] = waybillID
	}
	return r.db.WithContext(ctx).
		Model(&entity.Order{}).
		Where("id = ?", orderID).
		Updates(updates).Error
}
// GetDashboardStats calculates total orders, revenue, and pending counts.
func (r *orderRepository) GetDashboardStats(ctx context.Context) (totalOrders int64, revenue float64, pendingOrders int64, err error) {
	// 1. Total Orders
	if err = r.db.WithContext(ctx).Model(&entity.Order{}).Count(&totalOrders).Error; err != nil {
		return
	}

	// 2. Revenue (Sum of grand_total for paid/done orders)
	// We include: ORDER, PACKING, DELIVERY, DONE.
	// We exclude: PENDING, CANCELED, REFUNDED.
	paidStatuses := []string{entity.OrderStatusOrder, entity.OrderStatusPacking, entity.OrderStatusDelivery, entity.OrderStatusDone}
	if err = r.db.WithContext(ctx).Model(&entity.Order{}).
		Where("status IN ?", paidStatuses).
		Select("COALESCE(SUM(grand_total), 0)").
		Row().Scan(&revenue); err != nil {
		return
	}

	// 3. Pending Orders
	if err = r.db.WithContext(ctx).Model(&entity.Order{}).
		Where("status = ?", entity.OrderStatusPending).
		Count(&pendingOrders).Error; err != nil {
		return
	}

	return
}
