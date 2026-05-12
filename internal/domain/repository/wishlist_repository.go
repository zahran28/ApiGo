package repository

import (
	"context"
	"github.com/google/uuid"
	"zaza/internal/domain/entity"
)

// WishlistRepository menyediakan kontrak akses data untuk wishlist.
type WishlistRepository interface {
	GetByUserID(ctx context.Context, userID int64) ([]entity.WishlistItem, error)
	Add(ctx context.Context, userID int64, productID uuid.UUID) error
	Remove(ctx context.Context, userID int64, productID uuid.UUID) error
	Exists(ctx context.Context, userID int64, productID uuid.UUID) (bool, error)
}
