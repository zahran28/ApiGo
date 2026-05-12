package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"zaza/internal/domain/usecase"
	"zaza/internal/middleware"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/response"
	"zaza/internal/pkg/validator"
)

type BroadcastTemplateHandler struct {
	uc usecase.BroadcastTemplateUsecase
}

func NewBroadcastTemplateHandler(uc usecase.BroadcastTemplateUsecase) *BroadcastTemplateHandler {
	return &BroadcastTemplateHandler{uc: uc}
}

func (h *BroadcastTemplateHandler) RegisterRoutes(r chi.Router) {
	r.Route("/templates", func(r chi.Router) {
		r.Post("/", h.Create)
		r.Get("/", h.List)
		r.Get("/{id}", h.Get)
		r.Put("/{id}", h.Update)
		r.Delete("/{id}", h.Delete)
	})
}

func (h *BroadcastTemplateHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input usecase.CreateTemplateRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Invalid JSON format"))
		return
	}

	if errs := validator.Validate(input); errs != nil {
		response.ValidationError(w, r, errs)
		return
	}

	userID, ok := r.Context().Value(middleware.UserIDKey).(int64)
	if !ok {
		response.HandleError(w, r, apperror.ErrUnauthorized)
		return
	}

	template, err := h.uc.CreateTemplate(r.Context(), userID, &input)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.Created(w, r, "Broadcast template created successfully", template)
}

func (h *BroadcastTemplateHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 { page = 1 }
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 { limit = 10 }

	templates, total, err := h.uc.ListTemplates(r.Context(), limit, page)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	meta := &response.Meta{Page: page, Limit: limit, Total: total}
	response.OKList(w, r, templates, meta)
}

func (h *BroadcastTemplateHandler) Get(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Invalid ID format"))
		return
	}

	template, err := h.uc.GetTemplate(r.Context(), id)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	if template == nil {
		response.HandleError(w, r, apperror.ErrNotFound)
		return
	}

	response.OK(w, r, "Broadcast template retrieved successfully", template)
}

func (h *BroadcastTemplateHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Invalid ID format"))
		return
	}

	var input usecase.UpdateTemplateRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Invalid JSON format"))
		return
	}

	if errs := validator.Validate(input); errs != nil {
		response.ValidationError(w, r, errs)
		return
	}

	template, err := h.uc.UpdateTemplate(r.Context(), id, &input)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	if template == nil {
		response.HandleError(w, r, apperror.ErrNotFound)
		return
	}

	response.OK(w, r, "Broadcast template updated successfully", template)
}

func (h *BroadcastTemplateHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Invalid ID format"))
		return
	}

	if err := h.uc.DeleteTemplate(r.Context(), id); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.NoContent(w)
}
