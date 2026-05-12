package http

import (
	"encoding/json"
	"net/http"

	"zaza/internal/domain/usecase"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/response"
	"zaza/internal/middleware"

	"github.com/go-chi/chi/v5"
)

type StoreSettingsHandler struct {
	uc usecase.StoreSettingsUsecase
}

func NewStoreSettingsHandler(uc usecase.StoreSettingsUsecase) *StoreSettingsHandler {
	return &StoreSettingsHandler{uc: uc}
}

func (h *StoreSettingsHandler) RegisterRoutes(r chi.Router, authMiddleware, adminMiddleware func(http.Handler) http.Handler) {
	// Public endpoint (for footer, contact us page)
	r.Get("/", h.GetAllSettings)

	// Admin protected endpoint
	r.Group(func(r chi.Router) {
		r.Use(authMiddleware)
		r.Use(adminMiddleware)
		
		// RBAC Check
		r.Use(middleware.HasPermission("settings:write"))
		
		r.Put("/", h.UpdateSettings)
	})
}

func (h *StoreSettingsHandler) GetAllSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := h.uc.GetAllSettings(r.Context())
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Store settings retrieved", settings)
}

func (h *StoreSettingsHandler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Settings []struct {
			Key   string `json:"key"`
			Value string `json:"value"`
		} `json:"settings"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Invalid JSON format"))
		return
	}

	// Convert slice to map for usecase
	settingsMap := make(map[string]string)
	for _, s := range input.Settings {
		settingsMap[s.Key] = s.Value
	}

	if err := h.uc.UpdateSettings(r.Context(), settingsMap); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Store settings updated successfully", nil)
}
