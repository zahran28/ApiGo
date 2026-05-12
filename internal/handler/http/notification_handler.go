package http

import (
	"log/slog"
	"net/http"
	"strconv"

	"zaza/internal/domain/usecase"
	notifinfra "zaza/internal/infrastructure/notification"
	"zaza/internal/middleware"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/jwt"
	"zaza/internal/pkg/response"
	"zaza/internal/pkg/validator"
	"zaza/internal/domain/entity"
	"encoding/json"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// NotificationHandler menangani HTTP request untuk fitur notifikasi user.
type NotificationHandler struct {
	uc     usecase.NotificationUsecase
	wsHub  *notifinfra.WSHub
	secret string
}

// NewNotificationHandler membuat instance baru NotificationHandler.
func NewNotificationHandler(uc usecase.NotificationUsecase, wsHub *notifinfra.WSHub, jwtSecret string) *NotificationHandler {
	return &NotificationHandler{uc: uc, wsHub: wsHub, secret: jwtSecret}
}

// RegisterRoutes mendaftarkan rute-rute notifikasi ke chi router.
func (h *NotificationHandler) RegisterRoutes(r chi.Router) {
	// Standard Notifications (Existing)
	r.Get("/", h.GetNotifications)
	r.Put("/read-all", h.MarkAllAsRead)
	r.Get("/unread-count", h.GetUnreadCount)
	r.Put("/{id}/read", h.MarkAsRead)

	// Order Notifications (ZAZA FEATURE)
	r.Route("/order", func(r chi.Router) {
		r.Get("/", h.GetOrderNotifications)
		r.Get("/unread-count", h.GetOrderUnreadCount)
		r.Patch("/read-all", h.MarkOrderAllAsRead)
		r.Patch("/{id}/read", h.MarkOrderAsRead)
		r.Get("/stream", h.StreamNotifications) // SSE
	})

	// Web Push (New)
	r.Post("/push/subscribe", h.SubscribePush)
	r.Post("/push/unsubscribe", h.UnsubscribePush)
}

// ServeNotifWS handles the WebSocket upgrade for real-time notifications.
// The client authenticates via ?token=<jwt> or the zaza_token httpOnly cookie.
func (h *NotificationHandler) ServeNotifWS(w http.ResponseWriter, r *http.Request) {
	// Reuse the same helper already used by ChatHandler.
	tokenStr := extractWSToken(r)
	if tokenStr == "" {
		slog.Warn("Notification WS handshake rejected: missing token", "ip", r.RemoteAddr)
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrUnauthorized, "authentication token required (query param or cookie)"))
		return
	}

	claims, err := jwt.ValidateToken(tokenStr, h.secret)
	if err != nil {
		slog.Warn("Notification WS handshake rejected: invalid token", "err", err, "ip", r.RemoteAddr)
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrInvalidToken, "invalid or expired token"))
		return
	}

	h.wsHub.ServeWS(w, r, claims.UserID)
}

func (h *NotificationHandler) GetNotifications(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(int64)
	
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if page < 1 { page = 1 }
	if limit < 1 { limit = 20 }

	result, err := h.uc.GetNotifications(r.Context(), userID, page, limit)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	
	meta := &response.Meta{Page: page, Limit: limit, Total: result.Total}
	response.OKList(w, r, result.Notifications, meta)
}

func (h *NotificationHandler) MarkAsRead(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(int64)
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "ID notifikasi tidak valid"))
		return
	}

	if err := h.uc.MarkAsRead(r.Context(), id, userID); err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OK(w, r, "Notifikasi berhasil ditandai terbaca", nil)
}

func (h *NotificationHandler) MarkAllAsRead(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(int64)
	if err := h.uc.MarkAllAsRead(r.Context(), userID); err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OK(w, r, "Semua notifikasi ditandai terbaca", nil)
}

func (h *NotificationHandler) GetUnreadCount(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(int64)
	result, err := h.uc.GetUnreadCount(r.Context(), userID)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OK(w, r, "Jumlah notifikasi unread berhasil diambil", result)
}

// Order Notification Handlers

func (h *NotificationHandler) GetOrderNotifications(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(int64)
	
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if page < 1 { page = 1 }
	if limit < 1 { limit = 20 }

	result, err := h.uc.GetOrderNotifications(r.Context(), userID, page, limit)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	meta := &response.Meta{Page: page, Limit: limit, Total: result.Total}
	response.OKList(w, r, result.Notifications, meta)
}

func (h *NotificationHandler) GetOrderUnreadCount(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(int64)
	result, err := h.uc.GetOrderUnreadCount(r.Context(), userID)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OK(w, r, "Success", result)
}

func (h *NotificationHandler) MarkOrderAsRead(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(int64)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "ID notifikasi tidak valid"))
		return
	}

	if err := h.uc.MarkOrderAsRead(r.Context(), id, userID); err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OK(w, r, "Marked as read", nil)
}

func (h *NotificationHandler) MarkOrderAllAsRead(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(int64)
	if err := h.uc.MarkOrderAllAsRead(r.Context(), userID); err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OK(w, r, "All marked as read", nil)
}

func (h *NotificationHandler) StreamNotifications(w http.ResponseWriter, r *http.Request) {
	// ⚠️ Special case for SSE: We don't use standard response.HandleError 
	// because we need to hijack the connection.
	userID, ok := r.Context().Value(middleware.UserIDKey).(int64)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Create and serve the SSE connection
	// We need to access the Hub. Currently usecase holds it.
	// We'll cast the interface to implementation or add HandleStream to interface.
	// For simplicity, let's just implement a specialized Stream handler here
	// that communicates with the usecase.

	// Better way: usecase exposes ServeSSE(w, r, userID)
	// But our interface is generic. Let's cast it.
	type sseProvider interface {
		ServeSSE(w http.ResponseWriter, r *http.Request, userID int64)
	}

	if provider, ok := h.uc.(sseProvider); ok {
		provider.ServeSSE(w, r, userID)
		return
	}

	http.Error(w, "SSE not supported", http.StatusNotImplemented)
}

func (h *NotificationHandler) SubscribePush(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(int64)

	var sub entity.PushSubscription
	if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Invalid push subscription data"))
		return
	}

	if errs := validator.Validate(sub); errs != nil {
		response.ValidationError(w, r, errs)
		return
	}

	if err := h.uc.SubscribePush(r.Context(), userID, &sub); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Push subscription success", nil)
}

func (h *NotificationHandler) UnsubscribePush(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Endpoint string `json:"endpoint" validate:"required"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Invalid request"))
		return
	}

	if err := h.uc.UnsubscribePush(r.Context(), req.Endpoint); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Push unsubscription success", nil)
}
