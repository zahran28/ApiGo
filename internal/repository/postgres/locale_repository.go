package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
)

type localeRepository struct {
	db *sql.DB
}

// NewLocaleRepository membuat instance baru localeRepository dengan PostgreSQL.
func NewLocaleRepository(database *sql.DB) repository.LocaleRepository {
	return &localeRepository{db: database}
}

func (r *localeRepository) GetUserPreference(ctx context.Context, userID int64) (*entity.UserPreference, error) {
	var p entity.UserPreference
	query := `SELECT user_id, currency, country, updated_at FROM user_preferences WHERE user_id = $1`
	err := r.db.QueryRowContext(ctx, query, userID).Scan(&p.UserID, &p.Currency, &p.Country, &p.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Return nil if not found
		}
		return nil, fmt.Errorf("localeRepository.GetUserPreference: %w", err)
	}
	return &p, nil
}

func (r *localeRepository) UpsertUserPreference(ctx context.Context, pref *entity.UserPreference) error {
	query := `
		INSERT INTO user_preferences (user_id, currency, country, updated_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (user_id) DO UPDATE
		SET currency = EXCLUDED.currency, country = EXCLUDED.country, updated_at = NOW()
	`
	_, err := r.db.ExecContext(ctx, query, pref.UserID, pref.Currency, pref.Country)
	if err != nil {
		return fmt.Errorf("localeRepository.UpsertUserPreference: %w", err)
	}
	return nil
}

func (r *localeRepository) GetFXRate(ctx context.Context, from, to string) (*entity.FXRate, error) {
	var rate entity.FXRate
	query := `SELECT from_currency, to_currency, rate, updated_at FROM fx_rates WHERE from_currency = $1 AND to_currency = $2`
	err := r.db.QueryRowContext(ctx, query, from, to).Scan(
		&rate.FromCurrency, &rate.ToCurrency, &rate.Rate, &rate.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Return nil if not found
		}
		return nil, fmt.Errorf("localeRepository.GetFXRate: %w", err)
	}
	return &rate, nil
}

func (r *localeRepository) UpsertFXRate(ctx context.Context, rate *entity.FXRate) error {
	query := `
		INSERT INTO fx_rates (from_currency, to_currency, rate, updated_at)
		VALUES ($1, $2, $3, NOW())
		ON CONFLICT (from_currency, to_currency) DO UPDATE
		SET rate = EXCLUDED.rate, updated_at = NOW()
	`
	_, err := r.db.ExecContext(ctx, query, rate.FromCurrency, rate.ToCurrency, rate.Rate)
	if err != nil {
		return fmt.Errorf("localeRepository.UpsertFXRate: %w", err)
	}
	return nil
}
