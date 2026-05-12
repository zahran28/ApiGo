package usecase

import (
	"context"
	"zaza/internal/domain/entity"
)

// ============================================================
// REQUEST DTOs
// ============================================================

type SetPreferenceRequest struct {
	Currency string `json:"currency" validate:"required,len=3"`
	Country  string `json:"country" validate:"required,len=2"`
}

type UpdateFXRateRequest struct {
	FromCurrency string  `json:"from_currency" validate:"required,len=3"`
	ToCurrency   string  `json:"to_currency" validate:"required,len=3"`
	Rate         float64 `json:"rate" validate:"required,gt=0"`
}

// ============================================================
// RESPONSE DTOs
// ============================================================

type LocaleOptionsResponse struct {
	Countries  []entity.Country  `json:"countries"`
	Currencies []entity.Currency `json:"currencies"`
}

type PreferenceResponse struct {
	Currency string `json:"currency"`
	Country  string `json:"country"`
	Message  string `json:"message,omitempty"`
}

// ============================================================
// USECASE INTERFACE
// ============================================================

type LocaleUsecase interface {
	GetLocaleOptions(ctx context.Context) (*LocaleOptionsResponse, error)
	GetUserPreference(ctx context.Context, userID int64) (*PreferenceResponse, error)
	UpdateUserPreference(ctx context.Context, userID int64, req *SetPreferenceRequest) error
	GetFXRate(ctx context.Context, from, to string) (float64, error)
	UpdateFXRate(ctx context.Context, req *UpdateFXRateRequest) error
}
