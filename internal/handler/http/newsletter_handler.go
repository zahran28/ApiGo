package http

import (
	"encoding/json"
	"net/http"
	"zaza/internal/domain/usecase"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/response"
	"zaza/internal/pkg/validator"
)

type NewsletterHandler struct {
	newsletterUC usecase.NewsletterUsecase
}

func NewNewsletterHandler(newsletterUC usecase.NewsletterUsecase) *NewsletterHandler {
	return &NewsletterHandler{
		newsletterUC: newsletterUC,
	}
}

func (h *NewsletterHandler) Subscribe(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email string `json:"email" validate:"required,email"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Invalid JSON format"))
		return
	}

	if errs := validator.Validate(body); errs != nil {
		response.ValidationError(w, r, errs)
		return
	}

	if err := h.newsletterUC.Subscribe(r.Context(), body.Email); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Subscription successful! Welcome to ZAZA Newsletter.", nil)
}

func (h *NewsletterHandler) Verify(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		response.HandleError(w, r, apperror.New(http.StatusBadRequest, "MISSING_TOKEN", "Verification token is required."))
		return
	}

	if err := h.newsletterUC.Verify(r.Context(), token); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Your email has been successfully verified for ZAZA newsletter.", nil)
}
