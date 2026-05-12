package repository

import (
	"context"

	"github.com/google/uuid"
	"zaza/internal/domain/entity"
)

type BroadcastTemplateRepository interface {
	Create(ctx context.Context, template *entity.BroadcastTemplate) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.BroadcastTemplate, error)
	List(ctx context.Context, limit, offset int) ([]entity.BroadcastTemplate, int64, error)
	Update(ctx context.Context, template *entity.BroadcastTemplate) error
	Delete(ctx context.Context, id uuid.UUID) error
}
