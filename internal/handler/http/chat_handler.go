package http

import (
	"net/http"
	"strconv"

	"zaza/internal/domain/usecase"
	chatinfra "zaza/internal/infrastructure/chat"
	"zaza/internal/middleware"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/jwt"
	"zaza/internal/pkg/response"

	"github.com/go-chi/chi/v5"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// CheckOrigin dinonaktifkan agar bisa diuji dari browser manapun.
	// Di production, set ini ke whitelist domain yang diizinkan.
	CheckOrigin: func(r *http.Request) bool { return true },
}

// ChatHandler menangani WebSocket upgrade dan REST endpoints untuk modul Chat.
type ChatHandler struct {
	hub    *chatinfra.Hub
	svc    usecase.ChatUsecase
	secret string
}

// NewChatHandler membuat instance baru ChatHandler.
func NewChatHandler(hub *chatinfra.Hub, svc usecase.ChatUsecase, jwtSecret string) *ChatHandler {
	return &ChatHandler{hub: hub, svc: svc, secret: jwtSecret}
}

// extractWSToken takes token from query param or zaza_token cookie
func extractWSToken(r *http.Request) string {
	if t := r.URL.Query().Get("token"); t != "" && t != "__cookie__" {
		return t
	}
	if cookie, err := r.Cookie("zaza_token"); err == nil {
		return cookie.Value
	}
	return ""
}

// ServeWS mengupgrade koneksi HTTP ke WebSocket untuk customer.
func (h *ChatHandler) ServeWS(w http.ResponseWriter, r *http.Request) {
	tokenStr := extractWSToken(r)
	if tokenStr == "" {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrUnauthorized, "authentication token required (query or cookie)"))
		return
	}

	claims, err := jwt.ValidateToken(tokenStr, h.secret)
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrInvalidToken, "invalid or expired token"))
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	client := &chatinfra.Client{
		Hub:      h.hub,
		Conn:     conn,
		Send:     make(chan []byte, 256),
		RoomID:   chatinfra.BuildRoomID(claims.UserID),
		UserID:   claims.UserID,
		UserRole: claims.Role,
	}
	h.hub.Register <- client

	// Kirim pesan sistem setelah connect
	go client.WritePump()
	client.SystemMessage("Connected to ZAZA Live Chat. How can we help you?")
	client.ReadPump()
}

// AdminServeWS mengupgrade koneksi untuk admin yang bergabung ke room customer tertentu.
func (h *ChatHandler) AdminServeWS(w http.ResponseWriter, r *http.Request) {
	tokenStr := extractWSToken(r)
	if tokenStr == "" {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrUnauthorized, "authentication token required"))
		return
	}

	claims, err := jwt.ValidateToken(tokenStr, h.secret)
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrInvalidToken, "invalid or expired token"))
		return
	}

	if claims.Role != "admin" && claims.Role != "staff" {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrForbidden, "admin access required"))
		return
	}

	userIDStr := chi.URLParam(r, "user_id")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "invalid user_id"))
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	client := &chatinfra.Client{
		Hub:      h.hub,
		Conn:     conn,
		Send:     make(chan []byte, 256),
		RoomID:   chatinfra.BuildRoomID(userID), // Join ke room milik customer
		UserID:   claims.UserID,
		UserRole: claims.Role,
	}
	h.hub.Register <- client

	go client.WritePump()
	client.SystemMessage("Admin joined the chat room.")
	client.ReadPump()
}

// GetHistory mengembalikan riwayat chat untuk user yang sedang login.
func (h *ChatHandler) GetHistory(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int64)
	if !ok {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrUnauthorized, "authentication required"))
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 50
	}

	roomID := chatinfra.BuildRoomID(userID)
	history, err := h.svc.GetHistory(r.Context(), roomID, page, limit)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Chat history retrieved", history)
}

// GetAdminRooms mengembalikan semua active chat rooms (admin only).
func (h *ChatHandler) GetAdminRooms(w http.ResponseWriter, r *http.Request) {
	rooms, err := h.svc.GetActiveRooms(r.Context())
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OK(w, r, "Active chat rooms retrieved", rooms)
}

// GetAdminHistory mengembalikan riwayat chat untuk user tertentu (admin only).
func (h *ChatHandler) GetAdminHistory(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "user_id")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "invalid user_id"))
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 50
	}

	roomID := chatinfra.BuildRoomID(userID)
	history, err := h.svc.GetHistory(r.Context(), roomID, page, limit)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OK(w, r, "Chat history retrieved", history)
}

// RegisterRoutes mendaftarkan endpoint Chat ke router.
func (h *ChatHandler) RegisterRoutes(r chi.Router, authMiddleware, adminMiddleware func(http.Handler) http.Handler) {
	// WebSocket endpoints
	r.Get("/ws/chat", h.ServeWS)
	r.Get("/ws/admin/chat/{user_id}", h.AdminServeWS)

	// REST endpoints
	r.Route("/chat", func(r chi.Router) {
		r.Use(authMiddleware)
		r.Get("/history", h.GetHistory)
	})

	r.Route("/admin/chat", func(r chi.Router) {
		r.Use(authMiddleware)
		r.Use(adminMiddleware)
		r.Get("/rooms", h.GetAdminRooms)
		r.Get("/history/{user_id}", h.GetAdminHistory)
	})
}
