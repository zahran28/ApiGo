package repository

import (
	"context"

	"zaza/internal/domain/entity"
)

// ReviewRepository mendefinisikan operasi persistensi untuk ulasan produk.
type ReviewRepository interface {
	// Customer operations
	Create(ctx context.Context, review *entity.Review) error
	FindByProductID(ctx context.Context, productID string, limit, offset int) ([]entity.Review, int64, error)
	HasUserReviewedOrder(ctx context.Context, userID int64, productID string, orderID int64) (bool, error)
	GetAverageRating(ctx context.Context, productID string) (avgRating float64, totalCount int64, err error)
	// GetDistribution returns count per star (1-5) for a product.
	GetDistribution(ctx context.Context, productID string) (map[int]int64, error)
	// FindByUserID returns all reviews written by a specific user.
	FindByUserID(ctx context.Context, userID int64, limit, offset int) ([]entity.Review, int64, error)
	// SoftDelete marks a review as deleted (admin use — no ownership check).
	SoftDelete(ctx context.Context, reviewID int64) error
	// SoftDeleteByUser marks a review as deleted only if it belongs to the given user.
	// Returns false if the review was not found or doesn't belong to the user.
	SoftDeleteByUser(ctx context.Context, reviewID, userID int64) (bool, error)

	// Admin operations
	// FindAll returns all reviews across all products with user and product names.
	FindAll(ctx context.Context, limit, offset int) ([]entity.Review, int64, error)
	// ReplyReview adds an admin reply to a specific review.
	ReplyReview(ctx context.Context, reviewID int64, reply string) error

	// CountAll returns the total number of reviews across all products.
	CountAll(ctx context.Context) (int64, error)
}
