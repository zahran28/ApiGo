package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
)

type storeSettingsRepository struct {
	db *sql.DB
}

// NewStoreSettingsRepository membuat repository baru.
func NewStoreSettingsRepository(database *sql.DB) repository.StoreSettingsRepository {
	return &storeSettingsRepository{db: database}
}

func (r *storeSettingsRepository) GetAll(ctx context.Context) ([]*entity.StoreSetting, error) {
	var settings []*entity.StoreSetting
	query := `SELECT id, key, value, label, "group", type, description, updated_at FROM store_settings ORDER BY key`
	
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("storeSettingsRepository.GetAll: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var s entity.StoreSetting
		if err := rows.Scan(&s.ID, &s.Key, &s.Value, &s.Label, &s.Group, &s.Type, &s.Description, &s.UpdatedAt); err != nil {
			return nil, fmt.Errorf("storeSettingsRepository.GetAll scan: %w", err)
		}
		settings = append(settings, &s)
	}

	return settings, nil
}

func (r *storeSettingsRepository) GetByKey(ctx context.Context, key string) (*entity.StoreSetting, error) {
	var s entity.StoreSetting
	query := `SELECT id, key, value, label, "group", type, description, updated_at FROM store_settings WHERE key = $1`
	
	err := r.db.QueryRowContext(ctx, query, key).Scan(&s.ID, &s.Key, &s.Value, &s.Label, &s.Group, &s.Type, &s.Description, &s.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Return nil safely
		}
		return nil, fmt.Errorf("storeSettingsRepository.GetByKey: %w", err)
	}
	
	return &s, nil
}

func (r *storeSettingsRepository) Update(ctx context.Context, key string, value string) error {
	query := `
		INSERT INTO store_settings (key, value) 
		VALUES ($1, $2) 
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW()
	`
	_, err := r.db.ExecContext(ctx, query, key, value)
	if err != nil {
		return fmt.Errorf("storeSettingsRepository.Update: %w", err)
	}
	return nil
}

func (r *storeSettingsRepository) BulkUpdate(ctx context.Context, settings map[string]string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	query := `
		INSERT INTO store_settings (key, value) 
		VALUES ($1, $2) 
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW()
	`

	for k, v := range settings {
		_, err := tx.ExecContext(ctx, query, k, v)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("storeSettingsRepository.BulkUpdate key %s: %w", k, err)
		}
	}

	return tx.Commit()
}
