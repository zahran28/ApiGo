package postgres

import (
	"context"
	"database/sql"

	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
)

type bannerRepository struct {
	db *sql.DB
}

// NewBannerRepository membuat instance baru bannerRepository dengan PostgreSQL.
func NewBannerRepository(database *sql.DB) repository.BannerRepository {
	return &bannerRepository{db: database}
}

func (r *bannerRepository) Create(ctx context.Context, b *entity.Banner) error {
	query := `
		INSERT INTO banners (title, subtitle, image_url, link_url, position, is_active, sort_order)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at`

	return r.db.QueryRowContext(ctx, query,
		b.Title, b.Subtitle, b.ImageURL, b.LinkURL, b.Position, b.IsActive, b.SortOrder,
	).Scan(&b.ID, &b.CreatedAt, &b.UpdatedAt)
}

func (r *bannerRepository) Update(ctx context.Context, b *entity.Banner) error {
	query := `
		UPDATE banners SET 
			title = $1, subtitle = $2, image_url = $3, link_url = $4, 
			position = $5, is_active = $6, sort_order = $7, updated_at = NOW() 
		WHERE id = $8`

	_, err := r.db.ExecContext(ctx, query,
		b.Title, b.Subtitle, b.ImageURL, b.LinkURL, b.Position, b.IsActive, b.SortOrder, b.ID)
	return err
}

func (r *bannerRepository) GetActive(ctx context.Context, position string) ([]entity.Banner, error) {
	query := `SELECT id, title, subtitle, image_url, link_url, position, is_active, sort_order, created_at, updated_at 
			  FROM banners WHERE is_active = true AND position = $1 ORDER BY sort_order ASC`
	
	rows, err := r.db.QueryContext(ctx, query, position)
	if err != nil { return nil, err }
	defer rows.Close()

	var banners []entity.Banner
	for rows.Next() {
		var b entity.Banner
		if err := rows.Scan(&b.ID, &b.Title, &b.Subtitle, &b.ImageURL, &b.LinkURL, &b.Position, &b.IsActive, &b.SortOrder, &b.CreatedAt, &b.UpdatedAt); err != nil {
			return nil, err
		}
		banners = append(banners, b)
	}
	return banners, nil
}

func (r *bannerRepository) GetAll(ctx context.Context) ([]entity.Banner, error) {
	query := `SELECT id, title, subtitle, image_url, link_url, position, is_active, sort_order, created_at, updated_at FROM banners ORDER BY position ASC, sort_order ASC`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil { return nil, err }
	defer rows.Close()

	var banners []entity.Banner
	for rows.Next() {
		var b entity.Banner
		if err := rows.Scan(&b.ID, &b.Title, &b.Subtitle, &b.ImageURL, &b.LinkURL, &b.Position, &b.IsActive, &b.SortOrder, &b.CreatedAt, &b.UpdatedAt); err != nil {
			return nil, err
		}
		banners = append(banners, b)
	}
	return banners, nil
}

func (r *bannerRepository) ToggleStatus(ctx context.Context, id string) error {
	query := `UPDATE banners SET is_active = NOT is_active, updated_at = NOW() WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *bannerRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM banners WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}
