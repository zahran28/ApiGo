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
)

// AffiliateHandler handles HTTP requests for the affiliate program.
type AffiliateHandler struct {
	uc usecase.AffiliateUsecase
}

func NewAffiliateHandler(uc usecase.AffiliateUsecase) *AffiliateHandler {
	return &AffiliateHandler{uc: uc}
}

// --- Partner Self-Service Endpoints ---

// Register godoc
// @Summary Register as an affiliate partner
// @Tags affiliate
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param body body usecase.RegisterAffiliateRequest true "Registration"
// @Success 201 {object} response.SuccessResponse
// @Router /affiliate/register [post]
func (h *AffiliateHandler) Register(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromCtx(r)
	if err != nil {
		response.HandleError(w, r, apperror.ErrUnauthorized)
		return
	}

	var req usecase.RegisterAffiliateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Invalid request body"))
		return
	}

	if err := h.uc.Register(r.Context(), userID, &req); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.Created(w, r, "Pendaftaran afiliasi berhasil. Silakan setujui T&C untuk mulai.", nil)
}

// AcceptTerms godoc
// @Summary Accept affiliate terms & conditions
// @Tags affiliate
// @Security BearerAuth
// @Success 200 {object} response.SuccessResponse
// @Router /affiliate/accept-terms [post]
func (h *AffiliateHandler) AcceptTerms(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromCtx(r)
	if err != nil {
		response.HandleError(w, r, apperror.ErrUnauthorized)
		return
	}

	if err := h.uc.AcceptTerms(r.Context(), userID); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Syarat & Ketentuan berhasil disetujui. Akun afiliasi Anda kini aktif.", nil)
}

// GetDashboard godoc
// @Summary Get affiliate dashboard data
// @Tags affiliate
// @Security BearerAuth
// @Success 200 {object} response.SuccessResponse{data=usecase.AffiliateDashboardResponse}
// @Router /affiliate/dashboard [get]
func (h *AffiliateHandler) GetDashboard(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromCtx(r)
	if err != nil {
		response.HandleError(w, r, apperror.ErrUnauthorized)
		return
	}

	dash, err := h.uc.GetDashboard(r.Context(), userID)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Dashboard data retrieved", dash)
}

// GetAnalytics godoc
// @Summary Get affiliate analytics for a time period
// @Tags affiliate
// @Security BearerAuth
// @Param period query string false "Period: 7d, 30d, 90d" default(30d)
// @Success 200 {object} response.SuccessResponse{data=usecase.AffiliateAnalyticsResponse}
// @Router /affiliate/analytics [get]
func (h *AffiliateHandler) GetAnalytics(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromCtx(r)
	if err != nil {
		response.HandleError(w, r, apperror.ErrUnauthorized)
		return
	}

	period := r.URL.Query().Get("period")
	if period == "" {
		period = "30d"
	}

	analytics, err := h.uc.GetAnalytics(r.Context(), userID, period)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Analytics retrieved", analytics)
}

// GetReferrals godoc
// @Summary Get list of referrals
// @Tags affiliate
// @Security BearerAuth
// @Router /affiliate/referrals [get]
func (h *AffiliateHandler) GetReferrals(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromCtx(r)
	if err != nil {
		response.HandleError(w, r, apperror.ErrUnauthorized)
		return
	}

	limit := queryInt(r, "limit", 20)
	offset := queryInt(r, "offset", 0)

	refs, total, err := h.uc.GetMyReferrals(r.Context(), userID, limit, offset)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OKList(w, r, refs, &response.Meta{Total: total, Limit: limit})
}

// GetPayouts godoc
// @Summary Get list of payout requests
// @Tags affiliate
// @Security BearerAuth
// @Router /affiliate/payouts [get]
func (h *AffiliateHandler) GetPayouts(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromCtx(r)
	if err != nil {
		response.HandleError(w, r, apperror.ErrUnauthorized)
		return
	}

	limit := queryInt(r, "limit", 20)
	offset := queryInt(r, "offset", 0)

	payouts, total, err := h.uc.GetMyPayouts(r.Context(), userID, limit, offset)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OKList(w, r, payouts, &response.Meta{Total: total, Limit: limit})
}

// RequestPayout godoc
// @Summary Request a commission payout
// @Tags affiliate
// @Security BearerAuth
// @Accept json
// @Param body body usecase.RequestPayoutRequest true "Payout request"
// @Router /affiliate/payouts [post]
func (h *AffiliateHandler) RequestPayout(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromCtx(r)
	if err != nil {
		response.HandleError(w, r, apperror.ErrUnauthorized)
		return
	}

	var req usecase.RequestPayoutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Invalid request body"))
		return
	}

	if err := h.uc.RequestPayout(r.Context(), userID, &req); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.Created(w, r, "Permintaan penarikan dana berhasil dikirim", nil)
}

// UpdateSettings godoc
// @Summary Update affiliate payout preferences
// @Tags affiliate
// @Security BearerAuth
// @Accept json
// @Router /affiliate/settings [put]
func (h *AffiliateHandler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromCtx(r)
	if err != nil {
		response.HandleError(w, r, apperror.ErrUnauthorized)
		return
	}

	var req usecase.UpdateAffiliateSettingsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Invalid request body"))
		return
	}

	if err := h.uc.UpdateSettings(r.Context(), userID, &req); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Pengaturan afiliasi berhasil disimpan", nil)
}

// UseBalanceForShopping godoc
// @Summary Deduct affiliate balance for shopping
// @Tags affiliate
// @Security BearerAuth
// @Router /affiliate/use-balance [post]
func (h *AffiliateHandler) UseBalanceForShopping(w http.ResponseWriter, r *http.Request) {
	userID, err := getUserIDFromCtx(r)
	if err != nil {
		response.HandleError(w, r, apperror.ErrUnauthorized)
		return
	}

	var req struct {
		Amount float64 `json:"amount"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Invalid request body"))
		return
	}

	if err := h.uc.UseBalanceForShopping(r.Context(), userID, req.Amount); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Saldo afiliasi berhasil dikurangi", nil)
}

// --- Admin Endpoints ---

// AdminGetAllAffiliates godoc
// @Summary [Admin] List all affiliate partners
// @Tags affiliate-admin
// @Security BearerAuth
// @Router /admin/affiliates [get]
func (h *AffiliateHandler) AdminGetAllAffiliates(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 20)
	offset := queryInt(r, "offset", 0)

	affs, total, err := h.uc.GetAllAffiliates(r.Context(), limit, offset)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OKList(w, r, affs, &response.Meta{Total: total, Limit: limit})
}

// AdminGetAllPayouts godoc
// @Summary [Admin] List all payout requests
// @Tags affiliate-admin
// @Security BearerAuth
// @Param status query string false "Filter by status: PENDING, APPROVED, REJECTED, PAID"
// @Router /admin/affiliates/payouts [get]
func (h *AffiliateHandler) AdminGetAllPayouts(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	limit := queryInt(r, "limit", 20)
	offset := queryInt(r, "offset", 0)

	payouts, total, err := h.uc.GetAllPayouts(r.Context(), status, limit, offset)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OKList(w, r, payouts, &response.Meta{Total: total, Limit: limit})
}

// AdminUpdatePayoutStatus godoc
// @Summary [Admin] Approve, reject, or mark payout as paid
// @Tags affiliate-admin
// @Security BearerAuth
// @Param id path int true "Payout ID"
// @Accept json
// @Router /admin/affiliates/payouts/{id}/status [patch]
func (h *AffiliateHandler) AdminUpdatePayoutStatus(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "invalid payout ID"))
		return
	}

	var req usecase.UpdatePayoutStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Invalid request body"))
		return
	}

	if err := h.uc.UpdatePayoutStatus(r.Context(), id, &req); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Status payout berhasil diperbarui", nil)
}

// --- Helpers ---

func getUserIDFromCtx(r *http.Request) (int64, error) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int64)
	if !ok || userID == 0 {
		return 0, apperror.ErrUnauthorized
	}
	return userID, nil
}

func queryInt(r *http.Request, key string, def int) int {
	v, err := strconv.Atoi(r.URL.Query().Get(key))
	if err != nil || v <= 0 {
		return def
	}
	return v
}
