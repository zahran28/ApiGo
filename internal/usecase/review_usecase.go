package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	"zaza/internal/domain/usecase"
	"zaza/internal/pkg/apperror"
)

type reviewUsecase struct {
	reviewRepo  repository.ReviewRepository
	orderRepo   repository.OrderRepository
	productRepo repository.ProductRepository
	rdb         *redis.Client
}

// NewReviewUsecase membuat instance baru reviewUsecase.
func NewReviewUsecase(
	reviewRepo repository.ReviewRepository,
	orderRepo repository.OrderRepository,
	productRepo repository.ProductRepository,
	rdb *redis.Client,
) usecase.ReviewUsecase {
	return &reviewUsecase{
		reviewRepo:  reviewRepo,
		orderRepo:   orderRepo,
		productRepo: productRepo,
		rdb:         rdb,
	}
}

// CreateReview membuat ulasan baru setelah memvalidasi kepemilikan order.
// Mendukung dual-auth: review token (dari email) maupun JWT biasa.
func (u *reviewUsecase) CreateReview(ctx context.Context, userID int64, req *usecase.CreateReviewRequest) (*entity.Review, error) {
	// 1. Social Proof: Verifikasi order milik user dan statusnya valid
	order, err := u.orderRepo.FindByID(ctx, req.OrderID)
	if err != nil {
		return nil, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch order", err)
	}

	if order == nil || order.UserID != userID {
		return nil, apperror.New(http.StatusForbidden, "FORBIDDEN", "you do not own this order")
	}

	// Status ORDER (sudah dibayar & dikonfirmasi) atau DONE (selesai)
	if order.Status != entity.OrderStatusOrder &&
		order.Status != entity.OrderStatusPacking &&
		order.Status != entity.OrderStatusDelivery &&
		order.Status != entity.OrderStatusDone {
		return nil, apperror.New(http.StatusForbidden, "FORBIDDEN", "order must be confirmed or completed before reviewing")
	}

	// 2. Social Proof: Verifikasi produk ada di order tersebut
	productInOrder := false
	for _, item := range order.Items {
		if item.ProductID == req.ProductID {
			productInOrder = true
			break
		}
	}
	if !productInOrder {
		return nil, apperror.New(http.StatusForbidden, "FORBIDDEN", "product was not purchased in this order")
	}

	// 3. Cegah duplikat ulasan untuk order + produk yang sama
	hasReviewed, err := u.reviewRepo.HasUserReviewedOrder(ctx, userID, req.ProductID, req.OrderID)
	if err != nil {
		return nil, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to check existing reviews", err)
	}
	if hasReviewed {
		return nil, apperror.New(http.StatusConflict, "CONFLICT", "you have already reviewed this product for this order")
	}

	// 4. Simpan review
	review := &entity.Review{
		UserID:    userID,
		ProductID: req.ProductID,
		OrderID:   req.OrderID,
		Rating:    req.Rating,
		Comment:   req.Comment,
	}
	if err := u.reviewRepo.Create(ctx, review); err != nil {
		return nil, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to save review", err)
	}

	// 5. Background: recalculate dan persist average rating ke DB + Redis
	// HIGH-09: Use a timeout-bounded context to prevent orphaned writes on shutdown.
	go func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("PANIC in recalculateRating goroutine", "product_id", req.ProductID, "error", r)
			}
		}()
		bgCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		u.recalculateRating(bgCtx, req.ProductID)
	}()

	return review, nil
}

// GetProductReviews mengambil ulasan produk beserta summary statistik (avg, total, distribusi).
func (u *reviewUsecase) GetProductReviews(ctx context.Context, productID string, page, perPage int) (*usecase.ProductReviewsResponse, int64, error) {
	offset := (page - 1) * perPage

	reviews, total, err := u.reviewRepo.FindByProductID(ctx, productID, perPage, offset)
	if err != nil {
		return nil, 0, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch reviews", err)
	}

	// Ambil avg rating (dari cache Redis dulu, fallback ke DB)
	var avgRating float64
	var totalCount int64
	cacheKey := fmt.Sprintf("product_rating:%s", productID)
	if cached, cacheErr := u.rdb.Get(ctx, cacheKey).Float64(); cacheErr == nil {
		avgRating = cached
		totalCount = total
	} else {
		avgRating, totalCount, _ = u.reviewRepo.GetAverageRating(ctx, productID)
	}

	// Distribusi bintang
	dist, _ := u.reviewRepo.GetDistribution(ctx, productID)

	summary := usecase.ReviewSummary{
		AvgRating:  roundToOne(avgRating),
		TotalCount: totalCount,
		Distribution: usecase.RatingDistribution{
			Star1: dist[1],
			Star2: dist[2],
			Star3: dist[3],
			Star4: dist[4],
			Star5: dist[5],
		},
	}

	return &usecase.ProductReviewsResponse{
		Summary: summary,
		Reviews: reviews,
	}, total, nil
}

// GetMyReviews mengambil semua ulasan yang ditulis oleh user tertentu.
func (u *reviewUsecase) GetMyReviews(ctx context.Context, userID int64, page, perPage int) ([]entity.Review, int64, error) {
	if perPage <= 0 {
		perPage = 10
	}
	offset := (page - 1) * perPage

	reviews, total, err := u.reviewRepo.FindByUserID(ctx, userID, perPage, offset)
	if err != nil {
		return nil, 0, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch reviews", err)
	}
	return reviews, total, nil
}

// DeleteMyReview menghapus (soft-delete) ulasan milik user sendiri.
// Mengembalikan 403 jika ulasan tidak ditemukan atau bukan milik user.
func (u *reviewUsecase) DeleteMyReview(ctx context.Context, reviewID, userID int64) error {
	deleted, err := u.reviewRepo.SoftDeleteByUser(ctx, reviewID, userID)
	if err != nil {
		return apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to delete review", err)
	}
	if !deleted {
		return apperror.New(http.StatusForbidden, "FORBIDDEN", "review not found or you do not own it")
	}
	return nil
}

// GetAllReviews mengambil semua ulasan dari semua produk untuk admin dashboard.
func (u *reviewUsecase) GetAllReviews(ctx context.Context, page, perPage int) ([]entity.Review, int64, error) {
	if perPage <= 0 {
		perPage = 20
	}
	if perPage > 100 {
		perPage = 100
	}
	offset := (page - 1) * perPage

	reviews, total, err := u.reviewRepo.FindAll(ctx, perPage, offset)
	if err != nil {
		return nil, 0, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch reviews", err)
	}
	return reviews, total, nil
}

// ReplyReview memungkinkan admin/staff untuk membalas ulasan customer.
func (u *reviewUsecase) ReplyReview(ctx context.Context, reviewID int64, reply string) error {
	if reply == "" {
		return apperror.New(http.StatusBadRequest, "BAD_REQUEST", "reply text cannot be empty")
	}
	if err := u.reviewRepo.ReplyReview(ctx, reviewID, reply); err != nil {
		return apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to save reply", err)
	}
	return nil
}

// DeleteReview memungkinkan admin untuk menghapus ulasan manapun.
func (u *reviewUsecase) DeleteReview(ctx context.Context, reviewID int64) error {
	if err := u.reviewRepo.SoftDelete(ctx, reviewID); err != nil {
		return apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to delete review", err)
	}
	return nil
}

// recalculateRating menghitung ulang average rating dari DB dan memperbarui
// kolom products.average_rating, products.rating_count, dan Redis cache.
func (u *reviewUsecase) recalculateRating(ctx context.Context, productID string) {
	avg, count, err := u.reviewRepo.GetAverageRating(ctx, productID)
	if err != nil {
		slog.Error("Failed to get average rating", "product_id", productID, "err", err)
		return
	}

	// Update DB
	if dbErr := u.productRepo.UpdateRating(ctx, productID, avg, count); dbErr != nil {
		slog.Error("Failed to update product rating in DB", "product_id", productID, "err", dbErr)
	}

	// Update Redis cache (TTL 24 jam)
	cacheKey := fmt.Sprintf("product_rating:%s", productID)
	if cacheErr := u.rdb.Set(ctx, cacheKey, avg, 24*time.Hour).Err(); cacheErr != nil {
		slog.Warn("Failed to update rating cache", "product_id", productID, "err", cacheErr)
	}

	slog.Info("Product rating recalculated", "product_id", productID, "avg", avg, "count", count)
}

// roundToOne membulatkan float64 ke 1 desimal.
func roundToOne(v float64) float64 {
	return float64(int(v*10+0.5)) / 10
}
