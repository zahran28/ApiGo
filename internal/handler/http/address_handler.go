package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"zaza/internal/domain/entity"
	"zaza/internal/domain/usecase"
	"zaza/internal/middleware"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/response"
)

type AddressHandler struct {
	addressUC usecase.AddressUsecase
}

func NewAddressHandler(addressUC usecase.AddressUsecase) *AddressHandler {
	return &AddressHandler{addressUC: addressUC}
}

// RegisterRoutes registers the address endpoints to a router
func (h *AddressHandler) RegisterRoutes(r chi.Router) {
	r.Post("/", h.Create)
	r.Get("/", h.GetAll)
	r.Get("/{id}", h.GetByID)
	r.Put("/{id}", h.Update)
	r.Delete("/{id}", h.Delete)
	r.Patch("/{id}/primary", h.SetPrimary)
}

func (h *AddressHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int64)
	if !ok {
		response.HandleError(w, r, apperror.ErrUnauthorized)
		return
	}

	var req entity.Address
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.Wrap(http.StatusBadRequest, "BAD_REQUEST", "invalid JSON body", err))
		return
	}

	// Ideally validate `req` here with validator struct

	addr, err := h.addressUC.CreateAddress(r.Context(), userID, &req)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.Created(w, r, "address created successfully", addr)
}

func (h *AddressHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int64)
	if !ok {
		response.HandleError(w, r, apperror.ErrUnauthorized)
		return
	}

	addrs, err := h.addressUC.GetAddressList(r.Context(), userID)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "addresses retrieved successfully", addrs)
}

func (h *AddressHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int64)
	if !ok {
		response.HandleError(w, r, apperror.ErrUnauthorized)
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.ErrBadRequest)
		return
	}

	addr, err := h.addressUC.GetAddressByID(r.Context(), userID, id)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "address retrieved successfully", addr)
}

func (h *AddressHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int64)
	if !ok {
		response.HandleError(w, r, apperror.ErrUnauthorized)
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.ErrBadRequest)
		return
	}

	var req entity.Address
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.Wrap(http.StatusBadRequest, "BAD_REQUEST", "invalid JSON body", err))
		return
	}

	addr, err := h.addressUC.UpdateAddress(r.Context(), userID, id, &req)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "address updated successfully", addr)
}

func (h *AddressHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int64)
	if !ok {
		response.HandleError(w, r, apperror.ErrUnauthorized)
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.ErrBadRequest)
		return
	}

	if err := h.addressUC.DeleteAddress(r.Context(), userID, id); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "address deleted successfully", nil)
}

func (h *AddressHandler) SetPrimary(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int64)
	if !ok {
		response.HandleError(w, r, apperror.ErrUnauthorized)
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.ErrBadRequest)
		return
	}

	if err := h.addressUC.SetPrimaryAddress(r.Context(), userID, id); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "primary address set successfully", nil)
}
