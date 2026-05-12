package http

import (
	"encoding/json"
	"net/http"

	"zaza/internal/domain/usecase"
	"zaza/internal/middleware"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/response"
	"zaza/internal/pkg/validator"

	"github.com/go-chi/chi/v5"
)

// LocaleHandler menangani HTTP request untuk pengaturan lokal dan kurs mata uang.
type LocaleHandler struct {
	uc usecase.LocaleUsecase
}

// NewLocaleHandler membuat instance baru LocaleHandler.
func NewLocaleHandler(uc usecase.LocaleUsecase) *LocaleHandler {
	return &LocaleHandler{uc: uc}
}

// RegisterRoutes mendaftarkan rute-rute lokal ke chi router.
func (h *LocaleHandler) RegisterRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler, adminMiddleware func(http.Handler) http.Handler) {
	r.Route("/locale", func(r chi.Router) {
		r.Get("/options", h.GetLocaleOptions)
		r.Post("/guest", h.SetGuestPreference)

		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Get("/preference", h.GetMyPreference)
			r.Put("/preference", h.SetMyPreference)
		})

		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Use(adminMiddleware)
			r.Put("/fx-rates", h.UpdateFXRate)
		})
	})
}

func (h *LocaleHandler) GetLocaleOptions(w http.ResponseWriter, r *http.Request) {
	opts, err := h.uc.GetLocaleOptions(r.Context())
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OK(w, r, "Opsi lokal berhasil diambil", opts)
}

func (h *LocaleHandler) GetMyPreference(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(int64)
	pref, err := h.uc.GetUserPreference(r.Context(), userID)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OK(w, r, "Preferensi user berhasil diambil", pref)
}

func (h *LocaleHandler) SetMyPreference(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(int64)

	var req usecase.SetPreferenceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Format input tidak valid"))
		return
	}

	if errs := validator.Validate(req); errs != nil {
		response.ValidationError(w, r, errs)
		return
	}

	if err := h.uc.UpdateUserPreference(r.Context(), userID, &req); err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OK(w, r, "Preferensi berhasil disimpan", req)
}

func (h *LocaleHandler) SetGuestPreference(w http.ResponseWriter, r *http.Request) {
	var req usecase.SetPreferenceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Format input tidak valid"))
		return
	}

	// Guest preference is only validated here, client is responsible for storage (cookies/localStorage)
	if req.Currency != "IDR" && req.Currency != "USD" {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Hanya IDR dan USD yang didukung untuk tamu"))
		return
	}

	response.OK(w, r, "Preferensi tamu diterima", usecase.PreferenceResponse{
		Currency: req.Currency,
		Country:  req.Country,
		Message:  "Simpan preferensi ini di cookie atau localStorage di sisi client",
	})
}

func (h *LocaleHandler) UpdateFXRate(w http.ResponseWriter, r *http.Request) {
	var req usecase.UpdateFXRateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Format input tidak valid"))
		return
	}

	if errs := validator.Validate(req); errs != nil {
		response.ValidationError(w, r, errs)
		return
	}

	if err := h.uc.UpdateFXRate(r.Context(), &req); err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.OK(w, r, "Kurs berhasil diperbarui", nil)
}
