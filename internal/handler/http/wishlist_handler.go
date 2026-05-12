package http

import (
	"encoding/json"
	"net/http"

	"zaza/internal/domain/entity"
	"zaza/internal/domain/usecase"
	"zaza/internal/middleware"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/response"
	"zaza/internal/pkg/validator"

	"github.com/go-chi/chi/v5"
)

// WishlistHandler menangani HTTP request untuk fitur wishlist user.
type WishlistHandler struct {
	uc usecase.WishlistUsecase
}

// NewWishlistHandler membuat instance baru WishlistHandler.
func NewWishlistHandler(uc usecase.WishlistUsecase) *WishlistHandler {
	return &WishlistHandler{uc: uc}
}

// RegisterRoutes mendaftarkan rute-rute wishlist ke chi router.
// Diharapkan dipanggil di dalam group yang sudah memiliki authMiddleware.
func (h *WishlistHandler) RegisterRoutes(r chi.Router) {
	r.Get("/", h.GetWishlist)
	r.Post("/", h.AddToWishlist)
	r.Delete("/{product_id}", h.RemoveFromWishlist)
}

func (h *WishlistHandler) GetWishlist(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(int64)
	items, err := h.uc.GetWishlist(r.Context(), userID)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	if items == nil {
		items = []entity.WishlistItem{}
	}
	response.OKList(w, r, items, nil)
}

func (h *WishlistHandler) AddToWishlist(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(int64)

	var req usecase.AddToWishlistRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Format input tidak valid"))
		return
	}

	if errs := validator.Validate(req); errs != nil {
		response.ValidationError(w, r, errs)
		return
	}

	if err := h.uc.AddToWishlist(r.Context(), userID, req.ProductID); err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Created(w, r, "Produk berhasil ditambahkan ke wishlist", map[string]string{"product_id": req.ProductID})
}

func (h *WishlistHandler) RemoveFromWishlist(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(int64)
	productID := chi.URLParam(r, "product_id")
	if productID == "" {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "product_id diperlukan"))
		return
	}

	if err := h.uc.RemoveFromWishlist(r.Context(), userID, productID); err != nil {
		response.HandleError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
