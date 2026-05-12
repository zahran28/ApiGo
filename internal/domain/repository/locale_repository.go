package repository

import (
	"context"
	"zaza/internal/domain/entity"
)

// LocaleRepository menyediakan kontrak akses data untuk preferensi lokal dan kurs mata uang.
type LocaleRepository interface {
	GetUserPreference(ctx context.Context, userID int64) (*entity.UserPreference, error)
	UpsertUserPreference(ctx context.Context, pref *entity.UserPreference) error
	GetFXRate(ctx context.Context, from, to string) (*entity.FXRate, error)
	UpsertFXRate(ctx context.Context, rate *entity.FXRate) error
}
