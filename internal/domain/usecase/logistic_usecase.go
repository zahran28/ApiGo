package usecase

import (
	"context"

	"zaza/internal/domain/entity"
)

// LogisticWorkflowUsecase handles the logistics pipeline:
// verified → picking → ready_to_pack → ready_for_pickup → in_delivery
type LogisticWorkflowUsecase interface {
	// Admin — Verify & Lock
	VerifyAndLock(ctx context.Context, staffID, orderID int64, pickingStaffID int64, toteID string) (*entity.Order, error)
	BulkVerifyAndLock(ctx context.Context, staffID int64, orderIDs []int64, pickingStaffID int64, toteID string) error
	
	// PDF & Reports
	GetPickingList(ctx context.Context, orderID int64) (*entity.Order, error)
	GeneratePickingListPDF(ctx context.Context, orderID int64) ([]byte, error)
	GenerateBulkPickingListPDF(ctx context.Context, orderIDs []int64) ([]byte, error)

	// Shared — Evidence
	GeneratePresignedURL(ctx context.Context, orderID int64, stage, filename, contentType string) (presignedURL, publicURL string, err error)
	SaveEvidence(ctx context.Context, staffID, orderID int64, stage, imageURL, note string) error
	GetEvidences(ctx context.Context, orderID int64, stage string) ([]entity.OrderEvidence, error)

	// Gudang — Picking
	GetGudangOrders(ctx context.Context, staffID int64, limit, offset int) ([]entity.Order, int64, error)
	AcceptTask(ctx context.Context, staffID, orderID int64, toteID string) error
	PickItem(ctx context.Context, staffID, orderID, itemID int64) error
	HandoverToPacking(ctx context.Context, staffID, orderID int64) error

	// Packing
	GetPackingOrders(ctx context.Context, limit, offset int) ([]entity.Order, int64, error)
	CompletePacking(ctx context.Context, staffID, orderID int64) error

	// Delivery
	GetDeliveryOrders(ctx context.Context, limit, offset int) ([]entity.Order, int64, error)
	DispatchOrder(ctx context.Context, staffID, orderID int64) error

	// Staff listing for assignment dropdown
	ListStaff(ctx context.Context) ([]entity.User, error)
	UpdateHeartbeat(ctx context.Context, staffID int64) error
	FindBestStaffForPicking(ctx context.Context) (int64, error)
	AutoReassignStaleOrders(ctx context.Context) error
}
