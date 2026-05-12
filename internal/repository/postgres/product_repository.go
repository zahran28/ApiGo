package postgres

import (
	"context"
	"strings"

	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	"gorm.io/gorm"
)

type productRepository struct {
	db *gorm.DB
}

// NewProductRepository membuat instance baru productRepository dengan GORM.
func NewProductRepository(database *gorm.DB) repository.ProductRepository {
	return &productRepository{db: database}
}

func (r *productRepository) CreateCategory(ctx context.Context, cat *entity.Category) error {
	return r.db.WithContext(ctx).Create(cat).Error
}

func (r *productRepository) GetCategories(ctx context.Context) ([]entity.Category, error) {
	var categories []entity.Category
	err := r.db.WithContext(ctx).Order("name ASC").Find(&categories).Error
	return categories, err
}

func (r *productRepository) GetCategoryByID(ctx context.Context, id string) (*entity.Category, error) {
	var cat entity.Category
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&cat).Error
	return &cat, err
}

func (r *productRepository) UpdateCategory(ctx context.Context, cat *entity.Category) error {
	return r.db.WithContext(ctx).Save(cat).Error
}

func (r *productRepository) DeleteCategory(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&entity.Category{}, "id = ?", id).Error
}

func (r *productRepository) CreateProduct(ctx context.Context, p *entity.Product) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *productRepository) GetProductBySlug(ctx context.Context, slugStr string) (*entity.Product, error) {
	var p entity.Product
	err := r.db.WithContext(ctx).
		Where("slug = ? AND is_active = ?", slugStr, true).
		First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *productRepository) GetByID(ctx context.Context, id string) (*entity.Product, error) {
	var p entity.Product
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *productRepository) GetByIDs(ctx context.Context, ids []string) ([]entity.Product, error) {
	var products []entity.Product
	err := r.db.WithContext(ctx).Where("id IN ?", ids).Find(&products).Error
	return products, err
}

func (r *productRepository) SearchProducts(ctx context.Context, query string, categoryID string, minPrice, maxPrice float64, limit, offset int, status string) ([]entity.Product, int64, error) {
	var products []entity.Product
	db := r.db.WithContext(ctx).Model(&entity.Product{}).Preload("Category")

	switch status {
	case "active":
		db = db.Where("is_active = ?", true)
	case "inactive":
		db = db.Where("is_active = ?", false)
	case "low":
		db = db.Where("stock < 10")
	default:
		// "all" or guest search logic
		if status != "all" {
			db = db.Where("is_active = ?", true)
		}
	}

	if query != "" {
		// MED-V2-12: Escape special LIKE characters to prevent ReDoS on huge table scans
		safeQuery := strings.ReplaceAll(query, "%", "\\%")
		safeQuery = strings.ReplaceAll(safeQuery, "_", "\\_")

		// MED-V2-04: Ensure we use ILIKE securely to utilize pg_trgm indices externally.
		db = db.Where("name ILIKE ? OR description ILIKE ?", "%"+safeQuery+"%", "%"+safeQuery+"%")
	}

	if categoryID != "" {
		db = db.Where("category_id = ?", categoryID)
	}

	if minPrice > 0 {
		db = db.Where("price >= ?", minPrice)
	}

	if maxPrice > 0 {
		db = db.Where("price <= ?", maxPrice)
	}

	if limit <= 0 {
		limit = 20
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := db.Order("created_at DESC").Limit(limit).Offset(offset).Find(&products).Error
	return products, total, err
}

func (r *productRepository) UpdateProduct(ctx context.Context, p *entity.Product) error {
	return r.db.WithContext(ctx).Save(p).Error
}

func (r *productRepository) ToggleProductStatus(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Model(&entity.Product{}).
		Where("id = ?", id).
		Update("is_active", gorm.Expr("NOT is_active")).Error
}

func (r *productRepository) GetByIDForUpdate(ctx context.Context, tx *gorm.DB, id string) (*entity.Product, error) {
	var p entity.Product
	if err := tx.WithContext(ctx).Set("gorm:query_option", "FOR UPDATE").
		Where("id = ?", id).
		First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

// UpdateRating memperbarui kolom average_rating dan rating_count di tabel products.
// Dipanggil secara async setelah review dibuat atau dihapus.
func (r *productRepository) UpdateRating(ctx context.Context, productID string, avgRating float64, ratingCount int64) error {
	return r.db.WithContext(ctx).
		Model(&entity.Product{}).
		Where("id = ?", productID).
		Updates(map[string]interface{}{
			"average_rating": avgRating,
			"rating_count":   ratingCount,
		}).Error
}
// CountAll returns the total count of products in the database.
func (r *productRepository) CountAll(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entity.Product{}).Count(&count).Error
	return count, err
}
// CountStats returns total categories, low stock count, empty stock count, active and inactive products.
func (r *productRepository) CountStats(ctx context.Context, threshold int) (totalCategories, lowStockCount, emptyStockCount, activeProducts, inactiveProducts int64, err error) {
	// 1. Total Categories
	if err = r.db.WithContext(ctx).Model(&entity.Category{}).Count(&totalCategories).Error; err != nil {
		return
	}

	// 2. Low Stock Count (Items between 1 and threshold-1)
	if err = r.db.WithContext(ctx).Model(&entity.Product{}).
		Where("stock > 0 AND stock < ?", threshold).
		Count(&lowStockCount).Error; err != nil {
		return
	}

	// 3. Empty Stock Count (Items with exactly 0 stock)
	if err = r.db.WithContext(ctx).Model(&entity.Product{}).
		Where("stock <= 0").
		Count(&emptyStockCount).Error; err != nil {
		return
	}

	// 4. Active Products
	if err = r.db.WithContext(ctx).Model(&entity.Product{}).
		Where("is_active = ?", true).
		Count(&activeProducts).Error; err != nil {
		return
	}

	// 5. Inactive Products
	if err = r.db.WithContext(ctx).Model(&entity.Product{}).
		Where("is_active = ?", false).
		Count(&inactiveProducts).Error; err != nil {
		return
	}

	return
}

func (r *productRepository) IncrementStock(ctx context.Context, id string, amount int) error {
	return r.db.WithContext(ctx).Model(&entity.Product{}).
		Where("id = ?", id).
		Update("stock", gorm.Expr("stock + ?", amount)).Error
}
