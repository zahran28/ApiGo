package repository

import (
	"context"
	"zaza/internal/domain/entity"
)

// BannerRepository menyediakan kontrak akses data untuk banner.
type BannerRepository interface {
	Create(ctx context.Context, b *entity.Banner) error
	GetActive(ctx context.Context, position string) ([]entity.Banner, error)
	GetAll(ctx context.Context) ([]entity.Banner, error)
	Update(ctx context.Context, b *entity.Banner) error
	ToggleStatus(ctx context.Context, id string) error
	Delete(ctx context.Context, id string) error
}
