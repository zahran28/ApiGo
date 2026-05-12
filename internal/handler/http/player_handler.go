package http

import (
	"encoding/json"
	"net/http"

	"zaza/internal/domain/usecase"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/response"
	"zaza/internal/pkg/validator"

	"github.com/go-chi/chi/v5"
)

// PlayerHandler menangani HTTP request untuk fitur manajemen pemain.
type PlayerHandler struct {
	uc usecase.PlayerUsecase
}

// NewPlayerHandler membuat instance baru PlayerHandler.
func NewPlayerHandler(uc usecase.PlayerUsecase) *PlayerHandler {
	return &PlayerHandler{uc: uc}
}

// RegisterRoutes mendaftarkan rute-rute pemain ke chi router.
func (h *PlayerHandler) RegisterRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler, adminMiddleware func(http.Handler) http.Handler) {
	// Public
	r.Get("/players", h.GetPlayers)

	// Admin
	r.Route("/admin/players", func(r chi.Router) {
		r.Use(authMiddleware)
		r.Use(adminMiddleware)
		r.Get("/", h.GetAllAdmin)
		r.Post("/", h.CreatePlayer)
	})
}

func (h *PlayerHandler) CreatePlayer(w http.ResponseWriter, r *http.Request) {
	var req usecase.CreatePlayerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Format input tidak valid"))
		return
	}

	if errs := validator.Validate(req); errs != nil {
		response.ValidationError(w, r, errs)
		return
	}

	if err := h.uc.Create(r.Context(), &req); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.Created(w, r, "Pemain berhasil ditambahkan", nil)
}

func (h *PlayerHandler) GetPlayers(w http.ResponseWriter, r *http.Request) {
	players, err := h.uc.GetAllActive(r.Context())
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OK(w, r, "Daftar pemain aktif", players)
}

func (h *PlayerHandler) GetAllAdmin(w http.ResponseWriter, r *http.Request) {
	players, err := h.uc.GetAll(r.Context())
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OKList(w, r, players, nil)
}
