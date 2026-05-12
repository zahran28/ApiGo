package http

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"zaza/internal/domain/usecase"
	"zaza/internal/pkg/logistics"
	"zaza/internal/pkg/response"
)

type LogisticsHandler struct {
	logisticsUC usecase.LogisticsUsecase
}

func NewLogisticsHandler(luc usecase.LogisticsUsecase) *LogisticsHandler {
	return &LogisticsHandler{
		logisticsUC: luc,
	}
}

func (h *LogisticsHandler) RegisterRoutes(r chi.Router) {
	r.Get("/areas", h.SearchAreas)
	r.Post("/rates", h.GetRates)
}

func (h *LogisticsHandler) SearchAreas(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	countriesStr := r.URL.Query().Get("countries")
	var countries []string
	if countriesStr != "" {
		countries = strings.Split(countriesStr, ",")
	}
	
	areas, err := h.logisticsUC.SearchAreas(r.Context(), q, countries...)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OK(w, r, "Areas retrieved successfully", areas)
}

func (h *LogisticsHandler) GetRates(w http.ResponseWriter, r *http.Request) {
	var req logistics.RateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	rates, err := h.logisticsUC.GetRates(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	response.OK(w, r, "Shipping rates retrieved successfully", rates)
}
