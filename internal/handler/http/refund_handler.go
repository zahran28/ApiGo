package http

import (
	"encoding/json"
	"net/http"
	"strconv"
	"zaza/internal/domain/usecase"
	"zaza/internal/middleware"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/response"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type RefundHandler struct {
	uc usecase.RefundUsecase
}

func NewRefundHandler(uc usecase.RefundUsecase) *RefundHandler {
	return &RefundHandler{uc: uc}
}

func (h *RefundHandler) RegisterCustomerRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	r.With(authMiddleware).Get("/refunds", h.GetUserRefunds)
	r.Route("/orders/{id}/refund", func(r chi.Router) {
		r.Use(authMiddleware)
		r.Post("/", h.RequestRefund)
		r.Get("/", h.GetRefundStatus)
	})
}

func (h *RefundHandler) RegisterAdminRoutes(r chi.Router, adminMiddleware func(http.Handler) http.Handler) {
	r.Use(adminMiddleware)
	r.Get("/", h.AdminGetAllRefunds)
	r.Get("/{id}", h.AdminGetRefundByID)
	r.Patch("/{id}/approve", h.AdminApproveRefund)
	r.Patch("/{id}/reject", h.AdminRejectRefund)
}

func (h *RefundHandler) RequestRefund(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(int64)
	orderID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "ID pesanan tidak valid"))
		return
	}

	var req usecase.RefundRequestDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.ErrBadRequest)
		return
	}

	result, err := h.uc.RequestRefund(r.Context(), userID, orderID, req)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Permintaan refund berhasil diajukan", result)
}

func (h *RefundHandler) GetRefundStatus(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(int64)
	orderID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "ID pesanan tidak valid"))
		return
	}

	result, err := h.uc.GetRefundByOrderID(r.Context(), orderID, userID)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Status refund berhasil diambil", result)
}

func (h *RefundHandler) GetUserRefunds(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(int64)
	
	page := 1
	limit := 10
	if p, _ := strconv.Atoi(r.URL.Query().Get("page")); p > 0 {
		page = p
	}
	if l, _ := strconv.Atoi(r.URL.Query().Get("limit")); l > 0 {
		limit = l
	}

	result, total, err := h.uc.GetUserRefunds(r.Context(), userID, limit, page)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	meta := &response.Meta{
		Page:  page,
		Limit: limit,
		Total: total,
	}
	response.OKList(w, r, result, meta)
}

func (h *RefundHandler) AdminGetAllRefunds(w http.ResponseWriter, r *http.Request) {
	filter := usecase.RefundFilter{
		Status: r.URL.Query().Get("status"),
		Page:   1,
		Limit:  10,
	}
	if p, _ := strconv.Atoi(r.URL.Query().Get("page")); p > 0 {
		filter.Page = p
	}
	if l, _ := strconv.Atoi(r.URL.Query().Get("limit")); l > 0 {
		filter.Limit = l
	}

	if filter.Status == "" {
		filter.Status = "all"
	}

	results, total, err := h.uc.AdminGetAllRefunds(r.Context(), filter)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	meta := &response.Meta{Page: filter.Page, Limit: filter.Limit, Total: total}
	response.OKList(w, r, results, meta)
}

func (h *RefundHandler) AdminGetRefundByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "ID refund tidak valid"))
		return
	}

	result, err := h.uc.AdminGetRefundByID(r.Context(), id)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Detail refund berhasil diambil", result)
}

func (h *RefundHandler) AdminApproveRefund(w http.ResponseWriter, r *http.Request) {
	adminID, _ := r.Context().Value(middleware.UserIDKey).(int64)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "ID refund tidak valid"))
		return
	}

	result, err := h.uc.AdminApproveRefund(r.Context(), adminID, id)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Refund berhasil disetujui", result)
}

func (h *RefundHandler) AdminRejectRefund(w http.ResponseWriter, r *http.Request) {
	adminID, _ := r.Context().Value(middleware.UserIDKey).(int64)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "ID refund tidak valid"))
		return
	}

	var req struct {
		Note string `json:"note" validate:"required"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.ErrBadRequest)
		return
	}

	if req.Note == "" {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Alasan penolakan wajib diisi"))
		return
	}

	result, err := h.uc.AdminRejectRefund(r.Context(), adminID, id, req.Note)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Refund berhasil ditolak", result)
}
