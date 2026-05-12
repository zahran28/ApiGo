package http

import (
	"encoding/json"
	"net/http"

	"zaza/internal/domain/usecase"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/response"
	"zaza/internal/pkg/validator"

	"github.com/go-chi/chi/v5"
)

// BannerHandler menangani HTTP request untuk fitur banner promosi.
type BannerHandler struct {
	uc usecase.BannerUsecase
}

// NewBannerHandler membuat instance baru BannerHandler.
func NewBannerHandler(uc usecase.BannerUsecase) *BannerHandler {
	return &BannerHandler{uc: uc}
}

// RegisterRoutes mendaftarkan rute-rute banner ke chi router.
func (h *BannerHandler) RegisterRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler, adminMiddleware func(http.Handler) http.Handler) {
	// Public
	r.Get("/banners", h.GetBanners)

	// Admin
	r.Route("/admin/banners", func(r chi.Router) {
		r.Use(authMiddleware)
		r.Use(adminMiddleware)
		r.Get("/", h.GetAllBanners)
		r.Post("/", h.CreateBanner)
		r.Put("/{id}", h.UpdateBanner)
		r.Patch("/{id}/status", h.ToggleBannerStatus)
		r.Delete("/{id}", h.DeleteBanner)
	})
}

func (h *BannerHandler) CreateBanner(w http.ResponseWriter, r *http.Request) {
	var req usecase.CreateBannerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Format input tidak valid"))
		return
	}

	if errs := validator.Validate(req); errs != nil {
		response.ValidationError(w, r, errs)
		return
	}

	if err := h.uc.Create(r.Context(), &req); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.Created(w, r, "Banner created successfully", nil)
}

func (h *BannerHandler) UpdateBanner(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req usecase.CreateBannerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Format input tidak valid"))
		return
	}

	if errs := validator.Validate(req); errs != nil {
		response.ValidationError(w, r, errs)
		return
	}

	if err := h.uc.Update(r.Context(), id, &req); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Banner updated successfully", nil)
}

func (h *BannerHandler) GetBanners(w http.ResponseWriter, r *http.Request) {
	position := r.URL.Query().Get("position")
	if position == "" {
		position = "hero"
	}
	
	banners, err := h.uc.GetActiveByPosition(r.Context(), position)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OK(w, r, "Success", banners)
}

func (h *BannerHandler) GetAllBanners(w http.ResponseWriter, r *http.Request) {
	banners, err := h.uc.GetAll(r.Context())
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OKList(w, r, banners, nil)
}

func (h *BannerHandler) ToggleBannerStatus(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "ID banner wajib diisi"))
		return
	}

	if err := h.uc.ToggleStatus(r.Context(), id); err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OK(w, r, "Status updated", nil)
}

func (h *BannerHandler) DeleteBanner(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "ID banner wajib diisi"))
		return
	}

	if err := h.uc.Delete(r.Context(), id); err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OK(w, r, "Banner deleted", nil)
}
