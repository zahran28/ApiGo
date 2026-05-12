package http

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"zaza/internal/domain/usecase"
	"zaza/internal/middleware"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/response"
	"zaza/internal/pkg/validator"
)

// getSessionID extracts the session identifier (userID or guestSessionID) from request.
func getSessionID(r *http.Request) (string, error) {
	if userID, ok := r.Context().Value(middleware.UserIDKey).(int64); ok {
		return fmt.Sprintf("%d", userID), nil
	}
	// Fallback to Guest Session ID
	sessionID := r.Header.Get("X-Guest-Session")
	if sessionID != "" {
		return "guest_" + sessionID, nil
	}
	return "", apperror.WithMessage(apperror.ErrUnauthorized, "Unauthorized: login or guest session required")
}

// CheckoutHandler handles the 3-stage checkout flow.
type CheckoutHandler struct {
	checkoutUC usecase.CheckoutUsecase
}

func NewCheckoutHandler(checkoutUC usecase.CheckoutUsecase) *CheckoutHandler {
	return &CheckoutHandler{checkoutUC: checkoutUC}
}

func (h *CheckoutHandler) RegisterRoutes(r chi.Router) {
	r.Post("/address", h.SubmitAddress)
	r.Get("/shipping/rates", h.GetShippingRates)
	r.Post("/shipping", h.SelectShipping)
	r.Post("/payment", h.SubmitPayment)
	r.Get("/session", h.GetSession)
	r.Delete("/session", h.DeleteSession)
	r.Get("/validate-stock", h.ValidateStock)
	r.Get("/order-status/{orderNumber}", h.GetOrderStatus) // guest-accessible polling endpoint
}

// SubmitAddress handles Stage 1 of checkout.
func (h *CheckoutHandler) SubmitAddress(w http.ResponseWriter, r *http.Request) {
	sessionID, err := getSessionID(r)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	var req usecase.SubmitAddressRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "invalid request body: "+err.Error()))
		return
	}

	if errs := validator.Validate(req); errs != nil {
		slog.Warn("Validation failed for address submission", "errors", errs)
		response.ValidationError(w, r, errs)
		return
	}

	session, err := h.checkoutUC.SubmitAddress(r.Context(), sessionID, req)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.Created(w, r, "Address submitted successfully", session)
}

// GetShippingRates handles fetching available courier rates (Stage 2 - read).
func (h *CheckoutHandler) GetShippingRates(w http.ResponseWriter, r *http.Request) {
	sessionID, err := getSessionID(r)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	rates, err := h.checkoutUC.GetShippingRates(r.Context(), sessionID)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Shipping rates retrieved", rates)
}

// SelectShipping handles Stage 2 of checkout (courier selection).
func (h *CheckoutHandler) SelectShipping(w http.ResponseWriter, r *http.Request) {
	sessionID, err := getSessionID(r)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	var req usecase.SelectShippingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "invalid request body: "+err.Error()))
		return
	}

	if errs := validator.Validate(req); errs != nil {
		response.ValidationError(w, r, errs)
		return
	}

	session, err := h.checkoutUC.SelectShipping(r.Context(), sessionID, req)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Shipping selected", session)
}

// SubmitPayment handles Stage 3 of checkout (payment + order creation).
func (h *CheckoutHandler) SubmitPayment(w http.ResponseWriter, r *http.Request) {
	sessionID, err := getSessionID(r)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	var req usecase.SubmitPaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "invalid request body: "+err.Error()))
		return
	}

	if errs := validator.Validate(req); errs != nil {
		response.ValidationError(w, r, errs)
		return
	}

	result, err := h.checkoutUC.SubmitPayment(r.Context(), sessionID, req)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.Created(w, r, "Payment processed", result)
}

// GetSession returns the current checkout session for the user.
func (h *CheckoutHandler) GetSession(w http.ResponseWriter, r *http.Request) {
	sessionID, err := getSessionID(r)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	session, err := h.checkoutUC.GetSession(r.Context(), sessionID)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Session retrieved", session)
}

// DeleteSession cancels the active checkout session, explicitly unlocking the cart.
func (h *CheckoutHandler) DeleteSession(w http.ResponseWriter, r *http.Request) {
	sessionID, err := getSessionID(r)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	err = h.checkoutUC.DeleteSession(r.Context(), sessionID)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Checkout cancelled, cart unlocked", nil)
}

// GetOrderStatus returns the payment status of an order by OrderNumber.
// This endpoint is intentionally guest-accessible so the frontend can poll
// without requiring a JWT token (e.g. after 3DS completes in a popup).
func (h *CheckoutHandler) GetOrderStatus(w http.ResponseWriter, r *http.Request) {
	orderNumber := chi.URLParam(r, "orderNumber")
	if orderNumber == "" {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "order number is required"))
		return
	}

	// CRIT-04: Session requirement for ownership validation to prevent IDOR
	sessionID, err := getSessionID(r)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	status, err := h.checkoutUC.GetOrderStatus(r.Context(), orderNumber, sessionID)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Order status retrieved", map[string]string{"status": status})
}

// ValidateStock checks stock availability before checkout stages.
func (h *CheckoutHandler) ValidateStock(w http.ResponseWriter, r *http.Request) {
	sessionID, err := getSessionID(r)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	result, err := h.checkoutUC.ValidateStock(r.Context(), sessionID)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Stock validation completed", result)
}
