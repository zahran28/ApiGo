package http

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"zaza/internal/domain/usecase"
	"zaza/internal/middleware"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/response"
)

// LogisticWorkflowHandler handles all logistic workflow endpoints.
type LogisticWorkflowHandler struct {
	logisticUC usecase.LogisticWorkflowUsecase
}

// NewLogisticWorkflowHandler creates a new handler for logistics workflow.
func NewLogisticWorkflowHandler(logisticUC usecase.LogisticWorkflowUsecase) *LogisticWorkflowHandler {
	return &LogisticWorkflowHandler{logisticUC: logisticUC}
}

// ---- Admin: Verify & Lock ----

// VerifyAndLock handles POST /api/v1/staff/orders/:id/verify-and-lock
func (h *LogisticWorkflowHandler) VerifyAndLock(w http.ResponseWriter, r *http.Request) {
	staffID, _ := r.Context().Value(middleware.UserIDKey).(int64)
	orderID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.ErrBadRequest)
		return
	}

	var req struct {
		PickingStaffID int64  `json:"picking_staff_id"`
		ToteID         string `json:"tote_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.Wrap(http.StatusBadRequest, "BAD_REQUEST", "invalid JSON body", err))
		return
	}

	order, err := h.logisticUC.VerifyAndLock(r.Context(), staffID, orderID, req.PickingStaffID, req.ToteID)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "order verified, locked, and assigned successfully", order)
}

// BulkVerifyAndLock handles POST /api/v1/staff/orders/bulk-verify-and-lock
func (h *LogisticWorkflowHandler) BulkVerifyAndLock(w http.ResponseWriter, r *http.Request) {
	staffID, _ := r.Context().Value(middleware.UserIDKey).(int64)
	var req struct {
		OrderIDs       []int64 `json:"order_ids"`
		PickingStaffID int64   `json:"picking_staff_id"`
		ToteID         string  `json:"tote_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.Wrap(http.StatusBadRequest, "BAD_REQUEST", "invalid JSON body", err))
		return
	}
	if len(req.OrderIDs) == 0 {
		response.HandleError(w, r, apperror.New(http.StatusBadRequest, "BAD_REQUEST", "order_ids are required"))
		return
	}

	if err := h.logisticUC.BulkVerifyAndLock(r.Context(), staffID, req.OrderIDs, req.PickingStaffID, req.ToteID); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "bulk orders processed successfully", nil)
}

// GetPickingList handles GET /api/v1/staff/orders/:id/picking-list
func (h *LogisticWorkflowHandler) GetPickingList(w http.ResponseWriter, r *http.Request) {
	orderID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.ErrBadRequest)
		return
	}

	order, err := h.logisticUC.GetPickingList(r.Context(), orderID)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "picking list retrieved", order)
}

// DownloadPickingListPDF handles GET /api/v1/staff/orders/:id/picking-list/pdf
func (h *LogisticWorkflowHandler) DownloadPickingListPDF(w http.ResponseWriter, r *http.Request) {
	orderID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.ErrBadRequest)
		return
	}

	pdfBytes, err := h.logisticUC.GeneratePickingListPDF(r.Context(), orderID)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=picking_list_"+chi.URLParam(r, "id")+".pdf")
	w.Header().Set("Content-Length", strconv.Itoa(len(pdfBytes)))
	w.WriteHeader(http.StatusOK)
	w.Write(pdfBytes)
}

// DownloadBulkPickingListPDF handles GET /api/v1/staff/orders/bulk-picking-list/pdf?ids=1,2,3
func (h *LogisticWorkflowHandler) DownloadBulkPickingListPDF(w http.ResponseWriter, r *http.Request) {
	idsStr := r.URL.Query().Get("ids")
	if idsStr == "" {
		response.HandleError(w, r, apperror.New(http.StatusBadRequest, "BAD_REQUEST", "ids parameter required"))
		return
	}

	var orderIDs []int64
	for _, s := range strings.Split(idsStr, ",") {
		id, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
		if err == nil {
			orderIDs = append(orderIDs, id)
		}
	}

	pdfBytes, err := h.logisticUC.GenerateBulkPickingListPDF(r.Context(), orderIDs)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=bulk_picking_lists.pdf")
	w.Header().Set("Content-Length", strconv.Itoa(len(pdfBytes)))
	w.WriteHeader(http.StatusOK)
	w.Write(pdfBytes)
}

// ---- Shared: Evidence ----

// GeneratePresignedURL handles POST /api/v1/staff/orders/:id/evidence/presigned-url
func (h *LogisticWorkflowHandler) GeneratePresignedURL(w http.ResponseWriter, r *http.Request) {
	orderID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.ErrBadRequest)
		return
	}

	var req struct {
		Stage       string `json:"stage"`
		Filename    string `json:"filename"`
		ContentType string `json:"content_type"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.Wrap(http.StatusBadRequest, "BAD_REQUEST", "invalid JSON", err))
		return
	}

	if req.Stage == "" || req.Filename == "" || req.ContentType == "" {
		response.HandleError(w, r, apperror.New(http.StatusBadRequest, "BAD_REQUEST", "stage, filename, and content_type are required"))
		return
	}

	presignedURL, publicURL, err := h.logisticUC.GeneratePresignedURL(r.Context(), orderID, req.Stage, req.Filename, req.ContentType)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "presigned URL generated", map[string]string{
		"presigned_url": presignedURL,
		"public_url":    publicURL,
	})
}

// SaveEvidence handles POST /api/v1/staff/orders/:id/evidence
func (h *LogisticWorkflowHandler) SaveEvidence(w http.ResponseWriter, r *http.Request) {
	staffID, _ := r.Context().Value(middleware.UserIDKey).(int64)
	orderID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.ErrBadRequest)
		return
	}

	var req struct {
		Stage    string `json:"stage"`
		ImageURL string `json:"image_url"`
		Note     string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.Wrap(http.StatusBadRequest, "BAD_REQUEST", "invalid JSON", err))
		return
	}

	if req.Stage == "" || req.ImageURL == "" {
		response.HandleError(w, r, apperror.New(http.StatusBadRequest, "BAD_REQUEST", "stage and image_url are required"))
		return
	}

	if err := h.logisticUC.SaveEvidence(r.Context(), staffID, orderID, req.Stage, req.ImageURL, req.Note); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.Created(w, r, "evidence saved", nil)
}

// GetEvidences handles GET /api/v1/staff/orders/:id/evidence?stage=gudang
func (h *LogisticWorkflowHandler) GetEvidences(w http.ResponseWriter, r *http.Request) {
	orderID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.ErrBadRequest)
		return
	}

	stage := r.URL.Query().Get("stage")
	evidences, err := h.logisticUC.GetEvidences(r.Context(), orderID, stage)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "evidences retrieved", evidences)
}

// ---- Gudang ----

// GetGudangOrders handles GET /api/v1/staff/gudang/orders
func (h *LogisticWorkflowHandler) GetGudangOrders(w http.ResponseWriter, r *http.Request) {
	staffID, _ := r.Context().Value(middleware.UserIDKey).(int64)
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 {
		limit = 50
	}
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}

	orders, total, err := h.logisticUC.GetGudangOrders(r.Context(), staffID, limit, (page-1)*limit)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OKList(w, r, orders, &response.Meta{Page: page, Limit: limit, Total: total})
}

// AcceptTask handles POST /api/v1/staff/orders/:id/accept-task
func (h *LogisticWorkflowHandler) AcceptTask(w http.ResponseWriter, r *http.Request) {
	staffID, _ := r.Context().Value(middleware.UserIDKey).(int64)
	orderID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.ErrBadRequest)
		return
	}

	var req struct {
		ToteID string `json:"tote_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.Wrap(http.StatusBadRequest, "BAD_REQUEST", "invalid JSON", err))
		return
	}

	if err := h.logisticUC.AcceptTask(r.Context(), staffID, orderID, req.ToteID); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "task accepted", nil)
}

// PickItem handles PATCH /api/v1/staff/gudang/orders/:id/items/:itemId/pick
func (h *LogisticWorkflowHandler) PickItem(w http.ResponseWriter, r *http.Request) {
	staffID, _ := r.Context().Value(middleware.UserIDKey).(int64)
	orderID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.ErrBadRequest)
		return
	}
	itemID, err := strconv.ParseInt(chi.URLParam(r, "itemId"), 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.ErrBadRequest)
		return
	}

	if err := h.logisticUC.PickItem(r.Context(), staffID, orderID, itemID); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "item picked", nil)
}

// HandoverToPacking handles POST /api/v1/staff/gudang/orders/:id/handover
func (h *LogisticWorkflowHandler) HandoverToPacking(w http.ResponseWriter, r *http.Request) {
	staffID, _ := r.Context().Value(middleware.UserIDKey).(int64)
	orderID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.ErrBadRequest)
		return
	}

	if err := h.logisticUC.HandoverToPacking(r.Context(), staffID, orderID); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "order handed over to packing team", nil)
}

// ---- Packing ----

// GetPackingOrders handles GET /api/v1/staff/packing/orders
func (h *LogisticWorkflowHandler) GetPackingOrders(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 {
		limit = 50
	}
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}

	orders, total, err := h.logisticUC.GetPackingOrders(r.Context(), limit, (page-1)*limit)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OKList(w, r, orders, &response.Meta{Page: page, Limit: limit, Total: total})
}

// CompletePacking handles POST /api/v1/staff/packing/orders/:id/complete
func (h *LogisticWorkflowHandler) CompletePacking(w http.ResponseWriter, r *http.Request) {
	staffID, _ := r.Context().Value(middleware.UserIDKey).(int64)
	orderID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.ErrBadRequest)
		return
	}

	if err := h.logisticUC.CompletePacking(r.Context(), staffID, orderID); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "packing completed", nil)
}

// ---- Delivery ----

// GetDeliveryOrders handles GET /api/v1/staff/delivery/orders
func (h *LogisticWorkflowHandler) GetDeliveryOrders(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 {
		limit = 50
	}
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}

	orders, total, err := h.logisticUC.GetDeliveryOrders(r.Context(), limit, (page-1)*limit)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OKList(w, r, orders, &response.Meta{Page: page, Limit: limit, Total: total})
}

// DispatchOrder handles POST /api/v1/staff/delivery/orders/:id/dispatch
func (h *LogisticWorkflowHandler) DispatchOrder(w http.ResponseWriter, r *http.Request) {
	staffID, _ := r.Context().Value(middleware.UserIDKey).(int64)
	orderID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.ErrBadRequest)
		return
	}

	if err := h.logisticUC.DispatchOrder(r.Context(), staffID, orderID); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "order dispatched to courier", nil)
}

// ---- Staff Listing ----

// ListStaff handles GET /api/v1/staff/users/staff-list
func (h *LogisticWorkflowHandler) ListStaff(w http.ResponseWriter, r *http.Request) {
	users, err := h.logisticUC.ListStaff(r.Context())
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "staff list retrieved", users)
}

// Heartbeat handles POST /api/v1/staff/heartbeat
func (h *LogisticWorkflowHandler) Heartbeat(w http.ResponseWriter, r *http.Request) {
	staffID, ok := r.Context().Value(middleware.UserIDKey).(int64)
	if !ok {
		response.HandleError(w, r, apperror.ErrUnauthorized)
		return
	}

	if err := h.logisticUC.UpdateHeartbeat(r.Context(), staffID); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "heartbeat updated", nil)
}
