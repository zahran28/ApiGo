package repository

import (
	"context"

	"gorm.io/gorm"
	"zaza/internal/domain/entity"
)

// ProductRepository mendefinisikan kontrak akses data untuk produk dan kategori.
type ProductRepository interface {
	// Category
	CreateCategory(ctx context.Context, cat *entity.Category) error
	GetCategories(ctx context.Context) ([]entity.Category, error)
	GetCategoryByID(ctx context.Context, id string) (*entity.Category, error)
	UpdateCategory(ctx context.Context, cat *entity.Category) error
	DeleteCategory(ctx context.Context, id string) error

	// Product
	CreateProduct(ctx context.Context, p *entity.Product) error
	GetProductBySlug(ctx context.Context, slug string) (*entity.Product, error)
	GetByID(ctx context.Context, id string) (*entity.Product, error)
	GetByIDs(ctx context.Context, ids []string) ([]entity.Product, error)
	SearchProducts(ctx context.Context, query string, categoryID string, minPrice, maxPrice float64, limit, offset int, status string) ([]entity.Product, int64, error)
	UpdateProduct(ctx context.Context, p *entity.Product) error
	ToggleProductStatus(ctx context.Context, id string) error
	
	// UpdateRating memperbarui average_rating dan rating_count di tabel products
	// setelah review baru dibuat atau dihapus.
	UpdateRating(ctx context.Context, productID string, avgRating float64, ratingCount int64) error

	// Transactional helpers
	GetByIDForUpdate(ctx context.Context, tx *gorm.DB, id string) (*entity.Product, error)

	// CountAll returns the total count of products in the database.
	CountAll(ctx context.Context) (int64, error)

	// CountStats returns total categories, low stock count, empty stock count, active and inactive products.
	CountStats(ctx context.Context, threshold int) (totalCategories, lowStockCount, emptyStockCount, activeProducts, inactiveProducts int64, err error)

	// IncrementStock atomically adjusts the product stock.
	IncrementStock(ctx context.Context, id string, amount int) error
}
