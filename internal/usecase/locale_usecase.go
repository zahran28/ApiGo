package usecase

import (
	"context"
	"fmt"

	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	"zaza/internal/domain/usecase"
	"zaza/internal/pkg/apperror"
)

type localeUsecase struct {
	repo repository.LocaleRepository
}

// NewLocaleUsecase membuat instance baru localeUsecase.
func NewLocaleUsecase(repo repository.LocaleRepository) usecase.LocaleUsecase {
	return &localeUsecase{repo: repo}
}

func (u *localeUsecase) GetLocaleOptions(ctx context.Context) (*usecase.LocaleOptionsResponse, error) {
	return &usecase.LocaleOptionsResponse{
		Countries:  entity.SupportedCountries,
		Currencies: entity.SupportedCurrencies,
	}, nil
}

func (u *localeUsecase) GetUserPreference(ctx context.Context, userID int64) (*usecase.PreferenceResponse, error) {
	pref, err := u.repo.GetUserPreference(ctx, userID)
	if err != nil {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "gagal mengambil preferensi user")
	}

	if pref == nil {
		return &usecase.PreferenceResponse{
			Currency: "IDR",
			Country:  "ID",
		}, nil
	}

	return &usecase.PreferenceResponse{
		Currency: pref.Currency,
		Country:  pref.Country,
	}, nil
}

func (u *localeUsecase) UpdateUserPreference(ctx context.Context, userID int64, req *usecase.SetPreferenceRequest) error {
	if !u.isValidCurrency(req.Currency) {
		return apperror.WithMessage(apperror.ErrBadRequest,
			fmt.Sprintf("mata uang '%s' tidak didukung", req.Currency))
	}
	if !u.isValidCountry(req.Country) {
		return apperror.WithMessage(apperror.ErrBadRequest,
			fmt.Sprintf("negara '%s' tidak didukung", req.Country))
	}

	pref := &entity.UserPreference{
		UserID:   userID,
		Currency: req.Currency,
		Country:  req.Country,
	}
	if err := u.repo.UpsertUserPreference(ctx, pref); err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "gagal menyimpan preferensi user")
	}
	return nil
}

func (u *localeUsecase) GetFXRate(ctx context.Context, from, to string) (float64, error) {
	if from == to {
		return 1.0, nil
	}
	rate, err := u.repo.GetFXRate(ctx, from, to)
	if err != nil {
		return 1.0, nil // Fallback
	}
	if rate == nil {
		return 1.0, nil
	}
	return rate.Rate, nil
}

func (u *localeUsecase) UpdateFXRate(ctx context.Context, req *usecase.UpdateFXRateRequest) error {
	if req.Rate <= 0 {
		return apperror.WithMessage(apperror.ErrBadRequest, "kurs harus bernilai positif")
	}

	rate := &entity.FXRate{
		FromCurrency: req.FromCurrency,
		ToCurrency:   req.ToCurrency,
		Rate:         req.Rate,
	}
	if err := u.repo.UpsertFXRate(ctx, rate); err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "gagal memperbarui kurs")
	}
	return nil
}

// Helpers

func (u *localeUsecase) isValidCurrency(currency string) bool {
	for _, c := range entity.SupportedCurrencies {
		if c.Code == currency {
			return true
		}
	}
	return false
}

func (u *localeUsecase) isValidCountry(country string) bool {
	if country == "GLOBAL" {
		return true
	}
	for _, c := range entity.SupportedCountries {
		if c.Code == country {
			return true
		}
	}
	return false
}
