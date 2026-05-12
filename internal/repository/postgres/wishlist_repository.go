package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
)

type wishlistRepository struct {
	db *sql.DB
}

// NewWishlistRepository membuat instance baru wishlistRepository dengan PostgreSQL.
func NewWishlistRepository(database *sql.DB) repository.WishlistRepository {
	return &wishlistRepository{db: database}
}

func (r *wishlistRepository) GetByUserID(ctx context.Context, userID int64) ([]entity.WishlistItem, error) {
	query := `
		SELECT
			w.id, w.user_id, w.product_id, w.created_at,
			p.name, p.price, p.slug,
			COALESCE((p.images->0->>'url'), '') AS thumbnail_url,
			(p.stock > 0 AND p.is_active = TRUE AND p.deleted_at IS NULL) AS is_available
		FROM wishlists w
		JOIN products p ON p.id = w.product_id
		WHERE w.user_id = $1
		ORDER BY w.created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("wishlistRepository.GetByUserID: %w", err)
	}
	defer rows.Close()

	var items []entity.WishlistItem
	for rows.Next() {
		var item entity.WishlistItem
		if err := rows.Scan(
			&item.ID, &item.UserID, &item.ProductID, &item.CreatedAt,
			&item.ProductName, &item.ProductPrice, &item.ProductSlug,
			&item.ThumbnailURL, &item.IsAvailable,
		); err != nil {
			return nil, fmt.Errorf("wishlistRepository.GetByUserID scan: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *wishlistRepository) Add(ctx context.Context, userID int64, productID uuid.UUID) error {
	query := `
		INSERT INTO wishlists (user_id, product_id, created_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id, product_id) DO NOTHING
	`
	_, err := r.db.ExecContext(ctx, query, userID, productID, time.Now())
	if err != nil {
		return fmt.Errorf("wishlistRepository.Add: %w", err)
	}
	return nil
}

func (r *wishlistRepository) Remove(ctx context.Context, userID int64, productID uuid.UUID) error {
	query := `DELETE FROM wishlists WHERE user_id = $1 AND product_id = $2`
	_, err := r.db.ExecContext(ctx, query, userID, productID)
	if err != nil {
		return fmt.Errorf("wishlistRepository.Remove: %w", err)
	}
	return nil
}

func (r *wishlistRepository) Exists(ctx context.Context, userID int64, productID uuid.UUID) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM wishlists WHERE user_id = $1 AND product_id = $2)`
	err := r.db.QueryRowContext(ctx, query, userID, productID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("wishlistRepository.Exists: %w", err)
	}
	return exists, nil
}
