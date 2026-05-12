package usecase

import (
	"context"

	"zaza/internal/domain/entity"
)

type AddressUsecase interface {
	CreateAddress(ctx context.Context, userID int64, req *entity.Address) (*entity.Address, error)
	GetAddressByID(ctx context.Context, userID int64, addressID int64) (*entity.Address, error)
	GetAddressList(ctx context.Context, userID int64) ([]entity.Address, error)
	UpdateAddress(ctx context.Context, userID int64, addressID int64, req *entity.Address) (*entity.Address, error)
	DeleteAddress(ctx context.Context, userID int64, addressID int64) error
	SetPrimaryAddress(ctx context.Context, userID int64, addressID int64) error
}
