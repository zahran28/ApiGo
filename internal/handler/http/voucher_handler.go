package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"zaza/internal/domain/usecase"
	"zaza/internal/middleware"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/response"
	"zaza/internal/pkg/validator"

	"github.com/go-chi/chi/v5"
)

// VoucherHandler menangani HTTP request untuk fitur voucher diskon.
type VoucherHandler struct {
	uc usecase.VoucherUsecase
}

// NewVoucherHandler membuat instance baru VoucherHandler.
func NewVoucherHandler(uc usecase.VoucherUsecase) *VoucherHandler {
	return &VoucherHandler{uc: uc}
}

// RegisterRoutes mendaftarkan rute-rute voucher ke chi router.
func (h *VoucherHandler) RegisterRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler, adminMiddleware func(http.Handler) http.Handler) {
	// User Routes
	r.Route("/vouchers", func(r chi.Router) {
		r.Post("/validate", h.ValidateVoucher)
		
		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Post("/apply", h.ApplyVoucher)
		})
	})

	// Admin Routes
	r.Route("/admin/vouchers", func(r chi.Router) {
		r.Use(authMiddleware)
		r.Use(adminMiddleware)
		r.Get("/", h.ListVouchers)
		r.Post("/", h.CreateVoucher)
		r.Put("/{id}", h.UpdateVoucher)
		r.Delete("/{id}", h.DeactivateVoucher)
	})
}



func (h *VoucherHandler) ValidateVoucher(w http.ResponseWriter, r *http.Request) {
	// Attempt to get userID from JWT; for guests this will be 0
	userID, _ := r.Context().Value(middleware.UserIDKey).(int64)
	
	var req usecase.ValidateVoucherRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Format input tidak valid"))
		return
	}

	if errs := validator.Validate(req); errs != nil {
		response.ValidationError(w, r, errs)
		return
	}

	result, err := h.uc.ValidateVoucher(r.Context(), userID, &req)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OK(w, r, "Voucher valid", result)
}

func (h *VoucherHandler) ApplyVoucher(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(int64)

	var req usecase.ApplyVoucherRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Format input tidak valid"))
		return
	}

	if errs := validator.Validate(req); errs != nil {
		response.ValidationError(w, r, errs)
		return
	}

	result, err := h.uc.ApplyVoucher(r.Context(), userID, &req)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OK(w, r, "Voucher berhasil diterapkan", result)
}

func (h *VoucherHandler) CreateVoucher(w http.ResponseWriter, r *http.Request) {
	var req usecase.CreateVoucherRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Format input tidak valid"))
		return
	}

	if errs := validator.Validate(req); errs != nil {
		response.ValidationError(w, r, errs)
		return
	}

	v, err := h.uc.CreateVoucher(r.Context(), &req)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Created(w, r, "Voucher berhasil dibuat", v)
}

func (h *VoucherHandler) ListVouchers(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 10
	}

	vouchers, total, err := h.uc.ListVouchers(r.Context(), page, limit)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	meta := &response.Meta{
		Page:  page,
		Limit: limit,
		Total: total,
	}
	response.OKList(w, r, vouchers, meta)
}

func (h *VoucherHandler) UpdateVoucher(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "ID voucher tidak valid"))
		return
	}

	var req usecase.CreateVoucherRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Format input tidak valid"))
		return
	}

	if errs := validator.Validate(req); errs != nil {
		response.ValidationError(w, r, errs)
		return
	}

	if err := h.uc.UpdateVoucher(r.Context(), id, &req); err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OK(w, r, "Voucher berhasil diperbarui", nil)
}

func (h *VoucherHandler) DeactivateVoucher(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "ID voucher tidak valid"))
		return
	}

	if err := h.uc.DeactivateVoucher(r.Context(), id); err != nil {
		response.HandleError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
