package usecase

import (
	"context"
	"zaza/internal/domain/entity"
)

type StoreSettingsUsecase interface {
	GetAllSettings(ctx context.Context) ([]*entity.StoreSetting, error)
	GetSettingByKey(ctx context.Context, key string) (string, error)
	UpdateSettings(ctx context.Context, settings map[string]string) error
}
