package http

import (
	"encoding/json"
	"fmt"
	"net/http"

	"zaza/internal/domain/usecase"
	"zaza/internal/middleware"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/response"
	"zaza/internal/pkg/validator"

	"github.com/go-chi/chi/v5"
)

// CartHandler menangani HTTP request untuk fitur keranjang belanja.
type CartHandler struct {
	uc usecase.CartUsecase
}

// NewCartHandler membuat instance baru CartHandler.
func NewCartHandler(uc usecase.CartUsecase) *CartHandler {
	return &CartHandler{uc: uc}
}

// RegisterRoutes mendaftarkan rute-rute keranjang ke chi router.
func (h *CartHandler) RegisterRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	r.Route("/cart", func(r chi.Router) {
		r.Use(authMiddleware)
		r.Get("/", h.GetCart)
		r.Post("/", h.AddToCart)
		r.Put("/{product_id}", h.UpdateQuantity)
		r.Delete("/{product_id}", h.RemoveItem)
		r.Post("/merge", h.MergeCart)
	})
}

func (h *CartHandler) getCartSessionID(r *http.Request) (string, error) {
	if userID, ok := r.Context().Value(middleware.UserIDKey).(int64); ok {
		return fmt.Sprintf("%d", userID), nil
	}
	
	sessionID := r.Header.Get("X-Guest-Session")
	if sessionID != "" {
		return "guest_" + sessionID, nil
	}
	return "", apperror.WithMessage(apperror.ErrUnauthorized, "User ID atau X-Guest-Session tidak ditemukan")
}

func (h *CartHandler) AddToCart(w http.ResponseWriter, r *http.Request) {
	sessionID, err := h.getCartSessionID(r)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	var req usecase.AddToCartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Format input tidak valid"))
		return
	}

	if errs := validator.Validate(req); errs != nil {
		response.ValidationError(w, r, errs)
		return
	}

	err = h.uc.AddToCart(r.Context(), sessionID, &req)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Barang berhasil ditambahkan ke keranjang", nil)
}

func (h *CartHandler) GetCart(w http.ResponseWriter, r *http.Request) {
	sessionID, err := h.getCartSessionID(r)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	res, err := h.uc.GetCart(r.Context(), sessionID)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Keranjang berhasil diambil", res)
}

func (h *CartHandler) UpdateQuantity(w http.ResponseWriter, r *http.Request) {
	sessionID, err := h.getCartSessionID(r)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	productID := chi.URLParam(r, "product_id")

	var req usecase.UpdateCartQuantityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Format input tidak valid"))
		return
	}

	err = h.uc.UpdateQuantity(r.Context(), sessionID, productID, req.Quantity)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Jumlah barang berhasil diupdate", nil)
}

func (h *CartHandler) RemoveItem(w http.ResponseWriter, r *http.Request) {
	sessionID, err := h.getCartSessionID(r)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	productID := chi.URLParam(r, "product_id")

	err = h.uc.RemoveItem(r.Context(), sessionID, productID)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Barang berhasil dihapus dari keranjang", nil)
}

func (h *CartHandler) MergeCart(w http.ResponseWriter, r *http.Request) {
	userIDStr, err := h.getCartSessionID(r)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	guestSession := r.Header.Get("X-Guest-Session")
	if guestSession == "" {
		response.OK(w, r, "Tidak ada sesi guest yang perlu digabungkan", nil)
		return
	}

	err = h.uc.MergeCart(r.Context(), "guest_"+guestSession, userIDStr)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Keranjang guest berhasil digabungkan", nil)
}
