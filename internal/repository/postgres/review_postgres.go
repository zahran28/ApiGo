package postgres

import (
	"context"
	"time"

	"gorm.io/gorm"

	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
)

type reviewRepository struct {
	db *gorm.DB
}

// NewReviewRepository membuat instance baru reviewRepository dengan GORM.
func NewReviewRepository(db *gorm.DB) repository.ReviewRepository {
	return &reviewRepository{db: db}
}

// Create menyimpan review baru ke database.
func (r *reviewRepository) Create(ctx context.Context, review *entity.Review) error {
	return r.db.WithContext(ctx).Create(review).Error
}

// FindByProductID mengambil daftar review untuk sebuah produk, termasuk nama user (JOIN).
func (r *reviewRepository) FindByProductID(ctx context.Context, productID string, limit, offset int) ([]entity.Review, int64, error) {
	var reviews []entity.Review
	var total int64

	base := r.db.WithContext(ctx).Model(&entity.Review{}).Where("product_id = ? AND deleted_at IS NULL", productID)
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// JOIN ke users untuk mengambil nama user
	err := r.db.WithContext(ctx).
		Raw(`
			SELECT r.id, r.user_id, r.product_id, r.order_id, r.rating,
			       r.comment, r.admin_reply, r.replied_at, r.created_at, r.updated_at,
			       u.name AS user_name
			FROM reviews r
			LEFT JOIN users u ON u.id = r.user_id
			WHERE r.product_id = ? AND r.deleted_at IS NULL
			ORDER BY r.created_at DESC
			LIMIT ? OFFSET ?
		`, productID, limit, offset).
		Scan(&reviews).Error

	return reviews, total, err
}

// HasUserReviewedOrder memeriksa apakah user sudah pernah mereview produk untuk order tertentu.
func (r *reviewRepository) HasUserReviewedOrder(ctx context.Context, userID int64, productID string, orderID int64) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&entity.Review{}).
		Where("user_id = ? AND product_id = ? AND order_id = ? AND deleted_at IS NULL", userID, productID, orderID).
		Count(&count).Error
	return count > 0, err
}

// GetAverageRating menghitung rata-rata rating dan total review untuk sebuah produk dari DB.
func (r *reviewRepository) GetAverageRating(ctx context.Context, productID string) (float64, int64, error) {
	var result struct {
		Avg   float64
		Count int64
	}
	err := r.db.WithContext(ctx).
		Raw(`
			SELECT COALESCE(AVG(rating), 0) AS avg, COUNT(*) AS count
			FROM reviews
			WHERE product_id = ? AND deleted_at IS NULL
		`, productID).
		Scan(&result).Error
	return result.Avg, result.Count, err
}

// GetDistribution mengembalikan jumlah review per bintang (1-5) untuk sebuah produk.
func (r *reviewRepository) GetDistribution(ctx context.Context, productID string) (map[int]int64, error) {
	var rows []struct {
		Rating int
		Count  int64
	}
	err := r.db.WithContext(ctx).
		Raw(`
			SELECT rating, COUNT(*) AS count
			FROM reviews
			WHERE product_id = ? AND deleted_at IS NULL
			GROUP BY rating
		`, productID).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	dist := map[int]int64{1: 0, 2: 0, 3: 0, 4: 0, 5: 0}
	for _, row := range rows {
		if row.Rating >= 1 && row.Rating <= 5 {
			dist[row.Rating] = row.Count
		}
	}
	return dist, nil
}

// FindByUserID mengambil semua review yang ditulis oleh user tertentu.
func (r *reviewRepository) FindByUserID(ctx context.Context, userID int64, limit, offset int) ([]entity.Review, int64, error) {
	var reviews []entity.Review
	var total int64

	base := r.db.WithContext(ctx).Model(&entity.Review{}).Where("user_id = ? AND deleted_at IS NULL", userID)
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := r.db.WithContext(ctx).
		Raw(`
			SELECT r.id, r.user_id, r.product_id, r.order_id, r.rating,
			       r.comment, r.admin_reply, r.replied_at, r.created_at, r.updated_at,
			       p.name AS product_name
			FROM reviews r
			LEFT JOIN products p ON p.id = r.product_id
			WHERE r.user_id = ? AND r.deleted_at IS NULL
			ORDER BY r.created_at DESC
			LIMIT ? OFFSET ?
		`, userID, limit, offset).
		Scan(&reviews).Error

	return reviews, total, err
}

// SoftDelete menandai review sebagai dihapus (admin use — tanpa cek kepemilikan).
func (r *reviewRepository) SoftDelete(ctx context.Context, reviewID int64) error {
	return r.db.WithContext(ctx).
		Model(&entity.Review{}).
		Where("id = ?", reviewID).
		Update("deleted_at", time.Now()).Error
}

// SoftDeleteByUser menandai review sebagai dihapus hanya jika dimiliki oleh user tertentu.
// Mengembalikan (false, nil) jika review tidak ditemukan atau bukan milik user.
func (r *reviewRepository) SoftDeleteByUser(ctx context.Context, reviewID, userID int64) (bool, error) {
	result := r.db.WithContext(ctx).
		Model(&entity.Review{}).
		Where("id = ? AND user_id = ? AND deleted_at IS NULL", reviewID, userID).
		Update("deleted_at", time.Now())
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

// FindAll mengambil semua review dari semua produk untuk admin dashboard.
func (r *reviewRepository) FindAll(ctx context.Context, limit, offset int) ([]entity.Review, int64, error) {
	var reviews []entity.Review
	var total int64

	if err := r.db.WithContext(ctx).Model(&entity.Review{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if limit <= 0 {
		limit = 50
	}

	err := r.db.WithContext(ctx).
		Raw(`
			SELECT r.id, r.user_id, r.product_id, r.order_id, r.rating,
			       r.comment, r.admin_reply, r.replied_at, r.created_at, r.updated_at,
			       u.name AS user_name, p.name AS product_name
			FROM reviews r
			LEFT JOIN users u ON u.id = r.user_id
			LEFT JOIN products p ON p.id = r.product_id
			WHERE r.deleted_at IS NULL
			ORDER BY r.created_at DESC
			LIMIT ? OFFSET ?
		`, limit, offset).
		Scan(&reviews).Error

	return reviews, total, err
}

// ReplyReview menambahkan balasan admin ke sebuah review.
func (r *reviewRepository) ReplyReview(ctx context.Context, reviewID int64, reply string) error {
	now := time.Now()
	return r.db.WithContext(ctx).
		Model(&entity.Review{}).
		Where("id = ?", reviewID).
		Updates(map[string]interface{}{
			"admin_reply": reply,
			"replied_at":  now,
		}).Error
}
// CountAll returns the total number of reviews across all products.
func (r *reviewRepository) CountAll(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entity.Review{}).Where("deleted_at IS NULL").Count(&count).Error
	return count, err
}
