package repository

import (
	"context"
	"zaza/internal/domain/entity"
)

// CartRepository menyediakan kontrak untuk interaksi data keranjang belanja.
type CartRepository interface {
	SetItem(ctx context.Context, userID string, item entity.CartItem) error
	GetItems(ctx context.Context, userID string) ([]entity.CartItem, error)
	RemoveItem(ctx context.Context, userID string, productID string) error
	HasItem(ctx context.Context, userID string, productID string) (bool, error)
	IsLocked(ctx context.Context, userID string) (bool, error)
	Clear(ctx context.Context, userID string) error
}
