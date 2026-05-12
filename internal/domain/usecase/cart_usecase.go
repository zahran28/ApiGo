package usecase

import (
	"context"
	"zaza/internal/domain/entity"
)

// ============================================================
// REQUEST DTOs
// ============================================================

type AddToCartRequest struct {
	ProductID string `json:"product_id" validate:"required"`
	Size      string `json:"size"`
	Quantity  int    `json:"quantity" validate:"required,gt=0"`
}

type UpdateCartQuantityRequest struct {
	Quantity int `json:"quantity" validate:"required,gte=0"`
}

// ============================================================
// RESPONSE DTOs
// ============================================================

type CartResponse struct {
	Items      []entity.CartItem `json:"items"`
	TotalPrice float64           `json:"total_price"`
	TotalItems int               `json:"total_items"`
}

// ============================================================
// USECASE INTERFACE
// ============================================================

type CartUsecase interface {
	AddToCart(ctx context.Context, userID string, req *AddToCartRequest) error
	GetCart(ctx context.Context, userID string) (*CartResponse, error)
	UpdateQuantity(ctx context.Context, userID string, productID string, qty int) error
	RemoveItem(ctx context.Context, userID string, productID string) error
	ClearCart(ctx context.Context, userID string) error
	MergeCart(ctx context.Context, guestID string, userID string) error
}
