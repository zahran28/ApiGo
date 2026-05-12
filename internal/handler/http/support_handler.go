package http

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"zaza/internal/domain/entity"
	"zaza/internal/domain/usecase"
	"zaza/internal/middleware"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/response"

	"github.com/go-chi/chi/v5"
)

type SupportHandler struct {
	uc usecase.SupportUsecase
}

func NewSupportHandler(uc usecase.SupportUsecase) *SupportHandler {
	return &SupportHandler{uc: uc}
}

func (h *SupportHandler) SubmitMessage(w http.ResponseWriter, r *http.Request) {
	var msg entity.SupportMessage
	if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "invalid request body"))
		return
	}

	// If user is logged in, attach UserID
	if userID, ok := r.Context().Value(middleware.UserIDKey).(int64); ok {
		msg.UserID = &userID
	}

	if err := h.uc.SubmitMessage(r.Context(), &msg); err != nil {
		slog.Error("SupportHandler.CreateMessage failed", "error", err)
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "message submitted successfully", nil)
}

func (h *SupportHandler) GetAllMessagesAdmin(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	status := r.URL.Query().Get("status")
	if page < 1 { page = 1 }
	if limit < 1 { limit = 50 }

	msgs, total, err := h.uc.GetAllMessages(r.Context(), page, limit, status)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OKList(w, r, msgs, &response.Meta{
		Page:  page,
		Limit: limit,
		Total: total,
	})
}

func (h *SupportHandler) ResolveMessageAdmin(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "invalid id"))
		return
	}

	if err := h.uc.ResolveMessage(r.Context(), id); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "message resolved successfully", nil)
}

func (h *SupportHandler) ReplyMessageAdmin(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "invalid id"))
		return
	}

	var req struct {
		Reply string `json:"reply"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "invalid request body"))
		return
	}

	if err := h.uc.ReplyMessage(r.Context(), id, req.Reply); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "reply sent successfully", nil)
}

func (h *SupportHandler) ClaimMessageAdmin(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "invalid id"))
		return
	}

	staffID, ok := r.Context().Value(middleware.UserIDKey).(int64)
	if !ok {
		response.HandleError(w, r, apperror.ErrUnauthorized)
		return
	}

	if err := h.uc.ClaimMessage(r.Context(), id, staffID); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "message claimed successfully", nil)
}

func (h *SupportHandler) UnclaimMessageAdmin(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "invalid id"))
		return
	}

	if err := h.uc.UnclaimMessage(r.Context(), id); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "message unclaimed successfully", nil)
}

func (h *SupportHandler) MarkRepliedAdmin(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "invalid id"))
		return
	}

	method := r.URL.Query().Get("method")
	if err := h.uc.MarkReplied(r.Context(), id, method); err != nil {
		slog.Error("SupportHandler.MarkRepliedAdmin failed", "error", err, "id", id, "method", method)
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "message marked as replied", nil)
}

func (h *SupportHandler) UpdateInternalNotesAdmin(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "invalid id"))
		return
	}

	var req struct {
		Notes string `json:"notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "invalid request body"))
		return
	}

	if err := h.uc.UpdateInternalNotes(r.Context(), id, req.Notes); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "internal notes updated successfully", nil)
}

func (h *SupportHandler) RegisterRoutes(r chi.Router, optionalAuth, adminMiddleware func(http.Handler) http.Handler) {
	r.Route("/support", func(r chi.Router) {
		r.Use(optionalAuth)
		r.Post("/messages", h.SubmitMessage)
	})

	r.Route("/admin/support", func(r chi.Router) {
		r.Use(adminMiddleware)
		r.Get("/messages", h.GetAllMessagesAdmin)
		r.Patch("/messages/{id}/resolve", h.ResolveMessageAdmin)
		r.Post("/messages/{id}/reply", h.ReplyMessageAdmin)
		r.Post("/messages/{id}/claim", h.ClaimMessageAdmin)
		r.Delete("/messages/{id}/claim", h.UnclaimMessageAdmin)
		r.Post("/messages/{id}/mark-replied", h.MarkRepliedAdmin)
		r.Patch("/messages/{id}/notes", h.UpdateInternalNotesAdmin)
	})
}
