package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"zaza/internal/domain/usecase"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/response"
	"zaza/internal/middleware"
)

// ReviewHandler menangani HTTP request terkait ulasan produk.
type ReviewHandler struct {
	reviewUC usecase.ReviewUsecase
}

// NewReviewHandler membuat instance baru ReviewHandler.
func NewReviewHandler(reviewUC usecase.ReviewUsecase) *ReviewHandler {
	return &ReviewHandler{reviewUC: reviewUC}
}

// ─── Public ───────────────────────────────────────────────────────────────────

// GetProductReviews mengambil ulasan produk beserta summary rating dan histogram.
// GET /api/v1/products/{id}/reviews
//
// @Summary     Get product reviews
// @Description Mengambil daftar ulasan dan statistik rating untuk sebuah produk
// @Tags        reviews
// @Produce     json
// @Param       id      path     string true  "Product ID"
// @Param       page    query    int    false "Page number" default(1)
// @Param       limit   query    int    false "Items per page" default(10)
// @Success     200 {object} response.Response
// @Router      /products/{id}/reviews [get]
func (h *ReviewHandler) GetProductReviews(w http.ResponseWriter, r *http.Request) {
	productID := chi.URLParam(r, "id")
	if productID == "" {
		response.HandleError(w, r, apperror.ErrBadRequest)
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	perPage, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if perPage < 1 {
		perPage = 10
	}
	if perPage > 50 {
		perPage = 50
	}

	result, total, err := h.reviewUC.GetProductReviews(r.Context(), productID, page, perPage)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	meta := &response.Meta{
		Page:  page,
		Limit: perPage,
		Total: total,
	}

	response.OK(w, r, "reviews retrieved successfully", map[string]interface{}{
		"summary": result.Summary,
		"reviews": result.Reviews,
		"meta":    meta,
	})
}

// ─── Review Token (Email Link) ────────────────────────────────────────────────

// CreateReview menangani submit ulasan via review token JWT dari link email.
// POST /api/v1/reviews?token=xxx
//
// @Summary     Submit review via email token
// @Description Submit ulasan produk menggunakan review token dari email konfirmasi pengiriman
// @Tags        reviews
// @Accept      json
// @Produce     json
// @Param       token   query    string true "Review JWT token"
// @Param       body    body     usecase.CreateReviewRequest true "Review payload"
// @Success     201 {object} response.Response
// @Router      /reviews [post]
func (h *ReviewHandler) CreateReview(w http.ResponseWriter, r *http.Request) {
	userID, okUser := r.Context().Value("review_user_id").(int64)
	productID, okProd := r.Context().Value("review_product_id").(string)
	orderID, okOrder := r.Context().Value("review_order_id").(int64)

	if !okUser || !okProd || !okOrder {
		response.HandleError(w, r, apperror.New(http.StatusUnauthorized, "UNAUTHORIZED", "missing claims from review token"))
		return
	}

	var req usecase.CreateReviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.Wrap(http.StatusBadRequest, "BAD_REQUEST", "invalid JSON body", err))
		return
	}

	// Paksa pakai nilai dari token (trusted) — tidak bisa di-override oleh client
	req.ProductID = productID
	req.OrderID = orderID

	if req.Rating < 1 || req.Rating > 5 {
		response.HandleError(w, r, apperror.New(http.StatusBadRequest, "BAD_REQUEST", "rating must be between 1 and 5"))
		return
	}

	review, err := h.reviewUC.CreateReview(r.Context(), userID, &req)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.Created(w, r, "review submitted successfully", review)
}

// ─── Authenticated Customer (JWT) ─────────────────────────────────────────────

// CreateReviewAuth menangani submit ulasan via JWT biasa (user login).
// POST /api/v1/me/reviews
//
// @Summary     Submit review via JWT auth
// @Description Submit ulasan produk dari halaman produk untuk user yang sudah login
// @Tags        reviews
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       body body usecase.CreateReviewRequest true "Review payload (wajib isi product_id dan order_id)"
// @Success     201 {object} response.Response
// @Router      /me/reviews [post]
func (h *ReviewHandler) CreateReviewAuth(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int64)
	if !ok || userID == 0 {
		response.HandleError(w, r, apperror.New(http.StatusUnauthorized, "UNAUTHORIZED", "authentication required"))
		return
	}

	var req usecase.CreateReviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.Wrap(http.StatusBadRequest, "BAD_REQUEST", "invalid JSON body", err))
		return
	}

	if req.Rating < 1 || req.Rating > 5 {
		response.HandleError(w, r, apperror.New(http.StatusBadRequest, "BAD_REQUEST", "rating must be between 1 and 5"))
		return
	}
	if req.ProductID == "" {
		response.HandleError(w, r, apperror.New(http.StatusBadRequest, "BAD_REQUEST", "product_id is required"))
		return
	}
	if req.OrderID == 0 {
		response.HandleError(w, r, apperror.New(http.StatusBadRequest, "BAD_REQUEST", "order_id is required"))
		return
	}

	review, err := h.reviewUC.CreateReview(r.Context(), userID, &req)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.Created(w, r, "review submitted successfully", review)
}

// GetMyReviews mengambil semua ulasan yang pernah ditulis oleh user yang login.
// GET /api/v1/me/reviews
//
// @Summary     Get my reviews
// @Description Mengambil daftar ulasan yang pernah ditulis oleh user yang sedang login
// @Tags        reviews
// @Produce     json
// @Security    BearerAuth
// @Param       page  query int false "Page number" default(1)
// @Param       limit query int false "Items per page" default(10)
// @Success     200 {object} response.Response
// @Router      /me/reviews [get]
func (h *ReviewHandler) GetMyReviews(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int64)
	if !ok || userID == 0 {
		response.HandleError(w, r, apperror.New(http.StatusUnauthorized, "UNAUTHORIZED", "authentication required"))
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	perPage, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if perPage < 1 {
		perPage = 10
	}

	reviews, total, err := h.reviewUC.GetMyReviews(r.Context(), userID, page, perPage)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	meta := &response.Meta{Page: page, Limit: perPage, Total: total}
	response.OKList(w, r, reviews, meta)
}

// DeleteMyReview menghapus ulasan milik user yang sedang login.
// DELETE /api/v1/me/reviews/{id}
//
// @Summary     Delete my review
// @Description Menghapus ulasan yang ditulis oleh user sendiri
// @Tags        reviews
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Review ID"
// @Success     200 {object} response.Response
// @Router      /me/reviews/{id} [delete]
func (h *ReviewHandler) DeleteMyReview(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("user_id").(int64)
	if !ok || userID == 0 {
		response.HandleError(w, r, apperror.New(http.StatusUnauthorized, "UNAUTHORIZED", "authentication required"))
		return
	}

	reviewID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.ErrBadRequest)
		return
	}

	if err := h.reviewUC.DeleteMyReview(r.Context(), reviewID, userID); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "review deleted successfully", nil)
}

// ─── Admin ────────────────────────────────────────────────────────────────────

// GetAllReviews mengambil semua ulasan dari semua produk untuk admin dashboard.
// GET /api/v1/admin/reviews
//
// @Summary     Admin: Get all reviews
// @Tags        admin
// @Produce     json
// @Security    BearerAuth
// @Success     200 {object} response.Response
// @Router      /admin/reviews [get]
func (h *ReviewHandler) GetAllReviews(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	perPage, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if perPage <= 0 {
		perPage = 20
	}

	reviews, total, err := h.reviewUC.GetAllReviews(r.Context(), page, perPage)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	meta := &response.Meta{Page: page, Limit: perPage, Total: total}
	response.OKList(w, r, reviews, meta)
}

// ReplyReview memungkinkan admin/staff untuk membalas ulasan customer.
// POST /api/v1/admin/reviews/{id}/reply
//
// @Summary     Admin: Reply to a review
// @Tags        admin
// @Accept      json
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Review ID"
// @Success     200 {object} response.Response
// @Router      /admin/reviews/{id}/reply [post]
func (h *ReviewHandler) ReplyReview(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	reviewID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.ErrBadRequest)
		return
	}

	var req struct {
		Reply string `json:"reply"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.Wrap(http.StatusBadRequest, "BAD_REQUEST", "invalid JSON body", err))
		return
	}
	if req.Reply == "" {
		response.HandleError(w, r, apperror.New(http.StatusBadRequest, "BAD_REQUEST", "reply text is required"))
		return
	}

	if err := h.reviewUC.ReplyReview(r.Context(), reviewID, req.Reply); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "reply posted successfully", nil)
}

// DeleteReviewAdmin memungkinkan admin menghapus ulasan manapun.
// DELETE /api/v1/admin/reviews/{id}
//
// @Summary     Admin: Delete any review
// @Tags        admin
// @Produce     json
// @Security    BearerAuth
// @Param       id path int true "Review ID"
// @Success     200 {object} response.Response
// @Router      /admin/reviews/{id} [delete]
func (h *ReviewHandler) DeleteReviewAdmin(w http.ResponseWriter, r *http.Request) {
	reviewID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.ErrBadRequest)
		return
	}

	if err := h.reviewUC.DeleteReview(r.Context(), reviewID); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "review deleted successfully", nil)
}
