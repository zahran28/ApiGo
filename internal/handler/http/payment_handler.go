package http

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"zaza/internal/domain/usecase"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/response"
)

type PaymentHandler struct {
	paymentUC usecase.PaymentUsecase
}

func NewPaymentHandler(paymentUC usecase.PaymentUsecase) *PaymentHandler {
	return &PaymentHandler{paymentUC: paymentUC}
}

func (h *PaymentHandler) RegisterRoutes(r chi.Router) {
	// Midtrans webhook URL is public but Midtrans signs the request with SHA512.
	r.Post("/midtrans-webhook", h.HandleMidtransWebhook)
}

// HandleMidtransWebhook processes payment status updates from Midtrans.
// IMPORTANT: Always returns HTTP 200 regardless of outcome.
// Midtrans will retry if it receives a non-2xx response, causing duplicate processing.
// Errors are logged server-side for monitoring.
func (h *PaymentHandler) HandleMidtransWebhook(w http.ResponseWriter, r *http.Request) {
	// Batasi ukuran body untuk mencegah memory exhaustion (DoS via oversized payload)
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MB limit

	var payload map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		slog.Warn("Midtrans webhook: failed to decode payload", "error", err)
		// Still return 200 to stop Midtrans retrying a malformed payload
		response.OK(w, r, "received", nil)
		return
	}

	if err := h.paymentUC.HandleWebhook(r.Context(), payload); err != nil {
		// Log the error for investigation but DO NOT return 4xx/5xx.
		// A non-2xx response will cause Midtrans to retry the notification.
		slog.Error("Midtrans webhook: processing failed", "error", err,
			"order_id", payload["order_id"],
			"transaction_status", payload["transaction_status"],
		)
		response.OK(w, r, "received", nil)
		return
	}

	slog.Info("Midtrans webhook: processed successfully",
		"order_id", payload["order_id"],
		"transaction_status", payload["transaction_status"],
	)
	response.OK(w, r, "ok", nil)
}

// RefundOrderAdmin handles refund requests from admin
func (h *PaymentHandler) RefundOrderAdmin(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	orderID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.New(http.StatusBadRequest, "BAD_REQUEST", "invalid order id"))
		return
	}

	var req struct {
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.Wrap(http.StatusBadRequest, "BAD_REQUEST", "invalid JSON body", err))
		return
	}

	if req.Reason == "" {
		req.Reason = "Admin initiated refund"
	}

	if err := h.paymentUC.RefundOrder(r.Context(), orderID, req.Reason); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "refund initiated successfully", nil)
}
