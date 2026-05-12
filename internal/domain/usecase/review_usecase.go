package usecase

import (
	"context"

	"zaza/internal/domain/entity"
)

// ============================================================
// REQUEST DTOs
// ============================================================

// CreateReviewRequest adalah DTO untuk membuat ulasan baru.
// Bisa digunakan via review token (email) maupun via JWT biasa.
type CreateReviewRequest struct {
	ProductID string `json:"product_id" validate:"required"`
	OrderID   int64  `json:"order_id" validate:"required"`
	Rating    int    `json:"rating" validate:"required,min=1,max=5"`
	Comment   string `json:"comment"`
}

// ============================================================
// RESPONSE DTOs
// ============================================================

// RatingDistribution menyimpan jumlah ulasan per bintang (1-5).
type RatingDistribution struct {
	Star1 int64 `json:"star_1"`
	Star2 int64 `json:"star_2"`
	Star3 int64 `json:"star_3"`
	Star4 int64 `json:"star_4"`
	Star5 int64 `json:"star_5"`
}

// ReviewSummary merangkum statistik ulasan sebuah produk.
type ReviewSummary struct {
	AvgRating    float64            `json:"avg_rating"`
	TotalCount   int64              `json:"total_count"`
	Distribution RatingDistribution `json:"distribution"`
}

// ProductReviewsResponse adalah response dari GetProductReviews,
// berisi summary statistik dan list ulasan.
type ProductReviewsResponse struct {
	Summary ReviewSummary   `json:"summary"`
	Reviews []entity.Review `json:"reviews"`
}

// ============================================================
// USECASE INTERFACE
// ============================================================

// ReviewUsecase mendefinisikan business logic untuk ulasan produk.
type ReviewUsecase interface {
	// Submit ulasan — bisa via review token dari email atau via JWT biasa
	CreateReview(ctx context.Context, userID int64, req *CreateReviewRequest) (*entity.Review, error)

	// Public: ambil ulasan sebuah produk beserta summary statistik
	GetProductReviews(ctx context.Context, productID string, page, perPage int) (*ProductReviewsResponse, int64, error)

	// Customer: lihat ulasan yang pernah ditulis sendiri
	GetMyReviews(ctx context.Context, userID int64, page, perPage int) ([]entity.Review, int64, error)

	// Customer: hapus ulasan sendiri (soft-delete)
	DeleteMyReview(ctx context.Context, reviewID, userID int64) error

	// Admin
	GetAllReviews(ctx context.Context, page, perPage int) ([]entity.Review, int64, error)
	ReplyReview(ctx context.Context, reviewID int64, reply string) error
	// Admin: hapus ulasan apapun
	DeleteReview(ctx context.Context, reviewID int64) error
}
