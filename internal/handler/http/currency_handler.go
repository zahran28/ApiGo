package http

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"zaza/internal/pkg/currency"
	"zaza/internal/pkg/response"
)

// CurrencyHandler provides endpoints to fetch live exchange rates.
type CurrencyHandler struct {
	currencyService currency.Service
}

// NewCurrencyHandler creates a new instance of CurrencyHandler.
func NewCurrencyHandler(cs currency.Service) *CurrencyHandler {
	return &CurrencyHandler{currencyService: cs}
}

// RegisterRoutes sets up the currency-related routes.
func (h *CurrencyHandler) RegisterRoutes(r chi.Router) {
	r.Get("/rates", h.GetRates)
}

// GetRates fetches the IDR exchange rates.
func (h *CurrencyHandler) GetRates(w http.ResponseWriter, r *http.Request) {
	rates, err := h.currencyService.GetRates(r.Context(), "IDR")
	if err != nil {
		slog.Error("CurrencyHandler: Failed to fetch exchange rates", "error", err)
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Exchange rates retrieved successfully based on IDR", rates)
}
