package http

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	domainUsecase "zaza/internal/domain/usecase"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/response"
)

type AdminTaxHandler struct {
	usecase domainUsecase.TaxConfigUsecase
}

func NewAdminTaxHandler(usecase domainUsecase.TaxConfigUsecase) *AdminTaxHandler {
	return &AdminTaxHandler{usecase: usecase}
}

func (h *AdminTaxHandler) RegisterRoutes(r chi.Router) {
	r.Get("/", h.GetAll)
	r.Post("/", h.Create)
	r.Get("/{id}", h.GetByID)
	r.Put("/{id}", h.Update)
	r.Delete("/{id}", h.Delete)
	r.Patch("/{id}/toggle", h.ToggleStatus)
}

func (h *AdminTaxHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	onlyActive := r.URL.Query().Get("active_only") == "true"
	taxes, err := h.usecase.GetAllTaxes(r.Context(), onlyActive)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OK(w, r, "taxes retrieved successfully", taxes)
}

func (h *AdminTaxHandler) GetActive(w http.ResponseWriter, r *http.Request) {
	taxes, err := h.usecase.GetAllTaxes(r.Context(), true)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OK(w, r, "active taxes retrieved successfully", taxes)
}

func (h *AdminTaxHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req domainUsecase.TaxConfigDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, err.Error()))
		return
	}
	tax, err := h.usecase.CreateTax(r.Context(), &req)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Created(w, r, "tax config created successfully", tax)
}

func (h *AdminTaxHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "invalid uuid format"))
		return
	}
	tax, err := h.usecase.GetTaxByID(r.Context(), id)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OK(w, r, "tax config retrieved successfully", tax)
}

func (h *AdminTaxHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "invalid uuid format"))
		return
	}
	var req domainUsecase.TaxConfigDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, err.Error()))
		return
	}
	tax, err := h.usecase.UpdateTax(r.Context(), id, &req)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OK(w, r, "tax config updated successfully", tax)
}

func (h *AdminTaxHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "invalid uuid format"))
		return
	}
	err = h.usecase.DeleteTax(r.Context(), id)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OK(w, r, "tax config deleted successfully", nil)
}

func (h *AdminTaxHandler) ToggleStatus(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "invalid uuid format"))
		return
	}
	tax, err := h.usecase.ToggleTaxStatus(r.Context(), id)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OK(w, r, "tax config status toggled successfully", tax)
}
