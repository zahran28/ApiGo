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

type BroadcastHandler struct {
	uc usecase.BroadcastUsecase
}

func NewBroadcastHandler(uc usecase.BroadcastUsecase) *BroadcastHandler {
	return &BroadcastHandler{uc: uc}
}

func (h *BroadcastHandler) RegisterRoutes(r chi.Router) {
	r.Route("/broadcasts", func(r chi.Router) {
		r.Post("/", h.CreateAndSend)
		r.Get("/", h.ListBroadcasts)
		r.Get("/{id}", h.GetBroadcast)
		r.Get("/{id}/recipients", h.ListRecipients)
	})
}

func (h *BroadcastHandler) CreateAndSend(w http.ResponseWriter, r *http.Request) {
	var input usecase.CreateBroadcastRequest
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

	campaign, err := h.uc.CreateAndSend(r.Context(), userID, &input)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.Created(w, r, "Broadcast campaign created and sending started", campaign)
}

func (h *BroadcastHandler) ListBroadcasts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 { page = 1 }
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 { limit = 10 }

	campaigns, total, err := h.uc.ListBroadcasts(r.Context(), limit, page)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	meta := &response.Meta{Page: page, Limit: limit, Total: total}
	response.OKList(w, r, campaigns, meta)
}

func (h *BroadcastHandler) GetBroadcast(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Invalid ID format"))
		return
	}

	campaign, err := h.uc.GetBroadcast(r.Context(), id)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	if campaign == nil {
		response.HandleError(w, r, apperror.ErrNotFound)
		return
	}

	response.OK(w, r, "Broadcast campaign retrieved successfully", campaign)
}

func (h *BroadcastHandler) ListRecipients(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Invalid ID format"))
		return
	}

	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 { page = 1 }
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 { limit = 10 }

	recipients, total, err := h.uc.GetRecipients(r.Context(), id, limit, page)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	meta := &response.Meta{Page: page, Limit: limit, Total: total}
	response.OKList(w, r, recipients, meta)
}
