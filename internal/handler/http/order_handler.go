package http

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"zaza/internal/domain/usecase"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/pdf"
	"zaza/internal/pkg/response"
	"zaza/internal/middleware"
)

type OrderHandler struct {
	orderUC usecase.OrderUsecase
}

func NewOrderHandler(orderUC usecase.OrderUsecase) *OrderHandler {
	return &OrderHandler{orderUC: orderUC}
}

func (h *OrderHandler) RegisterRoutes(r chi.Router, authMiddleware, optionalAuth func(http.Handler) http.Handler) {
	r.With(authMiddleware).Post("/", h.CreateOrder)
	r.With(authMiddleware).Get("/", h.GetOrderList)
	r.With(authMiddleware).Get("/{id}", h.GetOrderDetail)
	// HIGH-01/HIGH-02: Use optionalAuth for receipt/invoice to support Guest Sessions and Order Numbers.
	// Ownership is still strictly validated in the usecase using X-Guest-Session.
	r.With(optionalAuth).Get("/{id}/receipt", h.GetDigitalReceipt)
	r.With(optionalAuth).Get("/{id}/invoice", h.DownloadInvoice)
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int64)
	if !ok {
		response.HandleError(w, r, apperror.ErrUnauthorized)
		return
	}

	var req usecase.CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.Wrap(http.StatusBadRequest, "BAD_REQUEST", "invalid JSON body", err))
		return
	}

	// Validate payload (e.g. using go-playground/validator in a real scenario)
	if req.AddressID == 0 || req.PaymentMethod == "" || req.ShippingService == "" {
		response.HandleError(w, r, apperror.New(http.StatusBadRequest, "BAD_REQUEST", "missing required fields"))
		return
	}

	order, err := h.orderUC.CreateOrderFromCart(r.Context(), userID, &req)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.Created(w, r, "order created successfully", order)
}

func (h *OrderHandler) GetOrderList(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int64)
	if !ok {
		response.HandleError(w, r, apperror.ErrUnauthorized)
		return
	}

	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 {
		limit = 3 // Default to 3 as requested by user
	}
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * limit

	slog.Debug("[OrderHandler] Fetching user orders", "userID", userID, "limit", limit, "page", page, "offset", offset)

	orders, total, err := h.orderUC.GetOrderList(r.Context(), userID, limit, offset)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	meta := &response.Meta{
		Page:  page,
		Limit: limit,
		Total: total,
	}

	response.OKList(w, r, orders, meta)
}

func (h *OrderHandler) GetOrderDetail(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int64)
	if !ok {
		response.HandleError(w, r, apperror.ErrUnauthorized)
		return
	}

	idStr := chi.URLParam(r, "id")
	orderID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.ErrBadRequest)
		return
	}

	order, err := h.orderUC.GetOrderDetail(r.Context(), userID, orderID)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "order detail retrieved successfully", order)
}

func (h *OrderHandler) DownloadInvoice(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int64)
	if !ok {
		response.HandleError(w, r, apperror.ErrUnauthorized)
		return
	}

	idStr := chi.URLParam(r, "id")
	orderID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.ErrBadRequest)
		return
	}

	// Fetch order details ensuring caller is the order owner
	order, err := h.orderUC.GetOrderDetail(r.Context(), userID, orderID)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	// Only generate invoice if order is paid or done
	if order.Status != "PAID" && order.Status != "DONE" {
		response.HandleError(w, r, apperror.New(http.StatusBadRequest, "BAD_REQUEST", "invoice is only available for paid orders"))
		return
	}

	// For demonstration, simulating PDF generator logic call
	// Needs import "zaza/internal/pkg/pdf"
	pdfBytes, err := pdf.GenerateInvoice(order)
	if err != nil {
		response.HandleError(w, r, apperror.Wrap(http.StatusInternalServerError, "INTERNAL_ERROR", "failed to generate invoice pdf", err))
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=invoice_"+idStr+".pdf")
	w.Header().Set("Content-Length", strconv.Itoa(len(pdfBytes)))
	w.WriteHeader(http.StatusOK)
	w.Write(pdfBytes)
}

func (h *OrderHandler) GetDigitalReceipt(w http.ResponseWriter, r *http.Request) {
	orderRef := chi.URLParam(r, "id")
	if orderRef == "" {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "order identifier is required"))
		return
	}

	sessionID, _ := h.getSessionID(r) // We allow empty sessionID if optionalAuth didn't find anything, but usecase will handle it.

	receipt, err := h.orderUC.GetDigitalReceiptUniversal(r.Context(), orderRef, sessionID)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "order receipt retrieved successfully", receipt)
}

// getSessionID extracts numeric UserID or "guest_" prefixed session ID.
func (h *OrderHandler) getSessionID(r *http.Request) (string, error) {
	if userID, ok := r.Context().Value(middleware.UserIDKey).(int64); ok && userID > 0 {
		return strconv.FormatInt(userID, 10), nil
	}
	guestID := r.Header.Get("X-Guest-Session")
	if guestID != "" {
		return "guest_" + guestID, nil
	}
	return "", apperror.ErrUnauthorized
}

func (h *OrderHandler) TrackOrder(w http.ResponseWriter, r *http.Request) {
	orderNumber := chi.URLParam(r, "order_number")
	email := r.URL.Query().Get("email")

	if orderNumber == "" || email == "" {
		response.HandleError(w, r, apperror.New(http.StatusBadRequest, "BAD_REQUEST", "order number and email are required"))
		return
	}

	trackingResp, err := h.orderUC.TrackOrder(r.Context(), orderNumber, email)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "tracking info retrieved successfully", trackingResp)
}

// GetAllOrdersAdmin returns all orders across all users (staff & admin).
func (h *OrderHandler) GetAllOrdersAdmin(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	status := q.Get("status")

	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 {
		limit = 100
	}
	if limit > 100 {
		limit = 100
	}
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * limit

	orders, total, err := h.orderUC.GetAllOrders(r.Context(), status, limit, offset)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	meta := &response.Meta{Page: page, Limit: limit, Total: total}
	response.OKList(w, r, orders, meta)
}

// UpdateOrderStatusAdmin updates an order's status and optional waybill ID (staff & admin).
func (h *OrderHandler) UpdateOrderStatusAdmin(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	orderID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.ErrBadRequest)
		return
	}

	var req struct {
		Status    string `json:"status"`
		WaybillID string `json:"waybill_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.Wrap(http.StatusBadRequest, "BAD_REQUEST", "invalid JSON body", err))
		return
	}
	if req.Status == "" {
		response.HandleError(w, r, apperror.New(http.StatusBadRequest, "BAD_REQUEST", "status is required"))
		return
	}

	userID, _ := r.Context().Value(middleware.UserIDKey).(int64)

	if err := h.orderUC.UpdateOrderStatus(r.Context(), userID, orderID, req.Status, req.WaybillID); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "order status updated successfully", nil)
}

// BulkUpdateOrderStatusAdmin updates multiple orders' statuses (staff & admin).
func (h *OrderHandler) BulkUpdateOrderStatusAdmin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		OrderIDs []int64 `json:"order_ids"`
		Status   string  `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.Wrap(http.StatusBadRequest, "BAD_REQUEST", "invalid JSON body", err))
		return
	}
	if len(req.OrderIDs) == 0 || req.Status == "" {
		response.HandleError(w, r, apperror.New(http.StatusBadRequest, "BAD_REQUEST", "order_ids and status are required"))
		return
	}
	// HIGH-04: Cap bulk operation size to prevent massive DB transactions.
	if len(req.OrderIDs) > 100 {
		response.HandleError(w, r, apperror.New(http.StatusBadRequest, "BAD_REQUEST", "maximum 100 orders per bulk operation"))
		return
	}

	userID, _ := r.Context().Value(middleware.UserIDKey).(int64)

	if err := h.orderUC.BulkUpdateOrderStatus(r.Context(), userID, req.OrderIDs, req.Status); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "bulk order statuses updated successfully", nil)
}


// DownloadShippingLabelAdmin returns a PDF for printing the shipping label.
func (h *OrderHandler) DownloadShippingLabelAdmin(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	orderID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.ErrBadRequest)
		return
	}

	pdfBytes, err := h.orderUC.GenerateShippingLabel(r.Context(), orderID)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=shipping_label_"+idStr+".pdf")
	w.Header().Set("Content-Length", strconv.Itoa(len(pdfBytes)))
	w.WriteHeader(http.StatusOK)
	w.Write(pdfBytes)
}

// AllocateBiteshipOrderAdmin requests a pickup/delivery from Biteship to retrieve the waybill.
func (h *OrderHandler) AllocateBiteshipOrderAdmin(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	orderID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.ErrBadRequest)
		return
	}

	if err := h.orderUC.AllocateBiteshipOrder(r.Context(), orderID); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "biteship order allocated successfully, waybill generated", nil)
}

// DownloadBulkShippingLabelsAdmin returns a combined PDF for printing shipping labels.
func (h *OrderHandler) DownloadBulkShippingLabelsAdmin(w http.ResponseWriter, r *http.Request) {
	idsStr := r.URL.Query().Get("ids")
	if idsStr == "" {
		response.HandleError(w, r, apperror.New(http.StatusBadRequest, "BAD_REQUEST", "ids parameter (comma separated) is required"))
		return
	}

	var orderIDs []int64
	for _, s := range strings.Split(idsStr, ",") {
		id, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
		if err == nil {
			orderIDs = append(orderIDs, id)
		}
	}

	if len(orderIDs) == 0 {
		response.HandleError(w, r, apperror.New(http.StatusBadRequest, "BAD_REQUEST", "invalid ids format"))
		return
	}

	pdfBytes, err := h.orderUC.GenerateBulkShippingLabels(r.Context(), orderIDs)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=bulk_shipping_labels.pdf")
	w.WriteHeader(http.StatusOK)
	w.Write(pdfBytes)
}
// GetDashboardStats returns summary data for the admin dashboard.
func (h *OrderHandler) GetDashboardStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.orderUC.GetDashboardStats(r.Context())
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "dashboard stats retrieved successfully", stats)
}

// GetOrderHistoryAdmin returns history for a specific order (staff & admin).
func (h *OrderHandler) GetOrderHistoryAdmin(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	orderID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.ErrBadRequest)
		return
	}

	histories, err := h.orderUC.GetOrderHistory(r.Context(), orderID)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "order history retrieved successfully", histories)
}
