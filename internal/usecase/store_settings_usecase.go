package usecase

import (
	"context"
	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	"zaza/internal/domain/usecase"
	"zaza/internal/pkg/apperror"
)

type storeSettingsUsecase struct {
	repo repository.StoreSettingsRepository
}

func NewStoreSettingsUsecase(repo repository.StoreSettingsRepository) usecase.StoreSettingsUsecase {
	return &storeSettingsUsecase{repo: repo}
}

func (u *storeSettingsUsecase) GetAllSettings(ctx context.Context) ([]*entity.StoreSetting, error) {
	settingsList, err := u.repo.GetAll(ctx)
	if err != nil {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "Gagal memuat pengaturan toko")
	}

	return settingsList, nil
}

func (u *storeSettingsUsecase) GetSettingByKey(ctx context.Context, key string) (string, error) {
	s, err := u.repo.GetByKey(ctx, key)
	if err != nil {
		return "", apperror.WithMessage(apperror.ErrInternalServer, "Gagal memuat pengaturan toko")
	}
	if s == nil {
		return "", nil
	}
	return s.Value, nil
}

func (u *storeSettingsUsecase) UpdateSettings(ctx context.Context, settings map[string]string) error {
	if len(settings) == 0 {
		return nil // Nothing to update
	}

	if err := u.repo.BulkUpdate(ctx, settings); err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "Gagal menyimpan pengaturan toko")
	}

	return nil
}
