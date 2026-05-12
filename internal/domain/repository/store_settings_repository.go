package repository

import (
	"context"
	"zaza/internal/domain/entity"
)

type StoreSettingsRepository interface {
	GetAll(ctx context.Context) ([]*entity.StoreSetting, error)
	GetByKey(ctx context.Context, key string) (*entity.StoreSetting, error)
	Update(ctx context.Context, key string, value string) error
	BulkUpdate(ctx context.Context, settings map[string]string) error
}
