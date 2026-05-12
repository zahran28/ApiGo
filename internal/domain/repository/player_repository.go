package repository

import (
	"context"
	"zaza/internal/domain/entity"
)

// PlayerRepository menyediakan kontrak akses data untuk pemain.
type PlayerRepository interface {
	Create(ctx context.Context, p *entity.Player) error
	GetAllActive(ctx context.Context) ([]entity.Player, error)
	GetAll(ctx context.Context) ([]entity.Player, error)
}
