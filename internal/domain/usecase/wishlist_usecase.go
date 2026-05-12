package usecase

import (
	"context"
	"zaza/internal/domain/entity"
)

// ============================================================
// REQUEST DTOs
// ============================================================

type AddToWishlistRequest struct {
	ProductID string `json:"product_id" validate:"required,uuid"`
}

// ============================================================
// USECASE INTERFACE
// ============================================================

type WishlistUsecase interface {
	GetWishlist(ctx context.Context, userID int64) ([]entity.WishlistItem, error)
	AddToWishlist(ctx context.Context, userID int64, productID string) error
	RemoveFromWishlist(ctx context.Context, userID int64, productID string) error
}
