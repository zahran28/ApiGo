package repository

import (
	"context"

	"zaza/internal/domain/entity"
)

// AddressRepository defines the interface for Address data operations.
type AddressRepository interface {
	Create(ctx context.Context, address *entity.Address) error
	FindByID(ctx context.Context, id int64) (*entity.Address, error)
	FindByUserID(ctx context.Context, userID int64) ([]entity.Address, error)
	FindIdentical(ctx context.Context, userID int64, address *entity.Address) (*entity.Address, error) // For deduplication
	Update(ctx context.Context, address *entity.Address) error
	Delete(ctx context.Context, id int64) error
	SetPrimary(ctx context.Context, userID, addressID int64) error
	Count(ctx context.Context, userID int64) (int64, error)
	GetDefault(ctx context.Context, userID int64) (*entity.Address, error)
}
