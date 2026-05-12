package http

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"zaza/internal/domain/usecase"
	"zaza/internal/middleware"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/response"
	"zaza/internal/pkg/validator"

	"github.com/go-chi/chi/v5"
)

// isProduction returns true when running in production environment.
func isProduction() bool {
	return os.Getenv("APP_ENV") == "production"
}

// setAuthCookies sets httpOnly access and refresh token cookies on the response.
func setAuthCookies(w http.ResponseWriter, accessToken, refreshToken string, accessExpiry, refreshExpiry int) {
	http.SetCookie(w, &http.Cookie{
		Name:     "zaza_token",
		Value:    accessToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   isProduction(),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   accessExpiry,
	})
	if refreshToken != "" {
		http.SetCookie(w, &http.Cookie{
			Name:     "zaza_refresh",
			Value:    refreshToken,
			Path:     "/api/v1/auth/refresh",
			HttpOnly: true,
			Secure:   isProduction(),
			SameSite: http.SameSiteLaxMode,
			MaxAge:   refreshExpiry,
		})
	}
}

// clearAuthCookies removes all auth cookies by setting MaxAge=-1.
func clearAuthCookies(w http.ResponseWriter) {
	for _, name := range []string{"zaza_token", "zaza_refresh"} {
		http.SetCookie(w, &http.Cookie{
			Name:     name,
			Value:    "",
			Path:     "/",
			HttpOnly: true,
			Secure:   isProduction(),
			SameSite: http.SameSiteLaxMode,
			Expires:  time.Unix(0, 0),
			MaxAge:   -1,
		})
	}
}

// AuthHandler menangani HTTP request untuk fitur autentikasi dan manajemen user.
type AuthHandler struct {
	uc          usecase.AuthUsecase
	frontendURL string
}

// NewAuthHandler membuat instance baru AuthHandler.
func NewAuthHandler(uc usecase.AuthUsecase, frontendURL string) *AuthHandler {
	return &AuthHandler{uc: uc, frontendURL: frontendURL}
}

// RegisterRoutes mendaftarkan rute-rute autentikasi ke chi router.
func (h *AuthHandler) RegisterRoutes(r chi.Router, authMiddleware, adminMiddleware, strictRateLimit func(http.Handler) http.Handler) {
	r.Route("/auth", func(r chi.Router) {
		// Endpoint sensitif: strict rate limit (5 req/menit per IP)
		r.Group(func(r chi.Router) {
			r.Use(strictRateLimit)
			r.Post("/register", h.Register)
			r.Post("/login", h.Login)
			r.Post("/forgot-password", h.ForgotPassword)
			r.Post("/reset-password", h.ResetPassword)
		})

		// Endpoint publik lainnya
		r.Post("/refresh", h.RefreshToken)
		r.Post("/exchange-token", h.ExchangeOAuthToken)

		// OAuth Redirects
		r.Get("/google", h.GoogleOAuthRedirect)
		r.Get("/google/callback", h.GoogleOAuthCallback)
		r.Get("/facebook", h.FacebookOAuthRedirect)
		r.Get("/facebook/callback", h.FacebookOAuthCallback)
		r.Post("/facebook/complete-profile", h.FacebookCompleteProfile)

		// Protected
		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Get("/me", h.GetMe)
			r.Post("/logout", h.Logout)
			r.Post("/link/{provider}", h.LinkProvider)
			r.Patch("/me/deactivate", h.DeactivateSelf)

			// MFA
			r.Get("/mfa/setup", h.SetupMFA)
			r.Post("/mfa/verify", h.VerifyMFA)
		})

		// Admin
		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Use(adminMiddleware)
			r.Get("/users", h.GetAllUsers)
			r.Post("/staff/register", h.RegisterStaff)
			r.Put("/users/{id}/role", h.UpdateUserRole)
			r.Put("/users/{id}/permissions", h.UpdateUserPermissions)
			r.Patch("/users/{id}/status", h.UpdateUserStatus)
			r.Post("/users/{id}/reset-password", h.AdminResetPassword)
		})
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var input usecase.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Invalid JSON format"))
		return
	}

	if errs := validator.Validate(input); errs != nil {
		response.ValidationError(w, r, errs)
		return
	}

	ip := h.getIP(r)
	ua := r.Header.Get("User-Agent")

	res, err := h.uc.Login(r.Context(), input.Email, input.Password, input.MFACode, ua, ip)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	// Set httpOnly cookies — aman dari XSS karena JavaScript tidak bisa baca.
	setAuthCookies(w, res.AccessToken, res.RefreshToken, res.ExpiresIn, 60*60*24*7)

	response.OK(w, r, "Login successful", res)
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var input usecase.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Invalid JSON format"))
		return
	}

	if errs := validator.Validate(input); errs != nil {
		response.ValidationError(w, r, errs)
		return
	}

	err := h.uc.Register(r.Context(), input.Name, input.Email, input.Password, "customer")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.Created(w, r, "Registration successful, please login", nil)
}

func (h *AuthHandler) GoogleOAuthRedirect(w http.ResponseWriter, r *http.Request) {
	authURL, err := h.uc.GoogleOAuthURL(r.Context())
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	http.Redirect(w, r, authURL, http.StatusFound)
}

func (h *AuthHandler) GoogleOAuthCallback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")

	if code == "" || state == "" {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "code and state are required"))
		return
	}

	tempCode, err := h.uc.GoogleCallback(r.Context(), code, state)
	if err != nil {
		http.Redirect(w, r, h.frontendURL+"/login?error=Google+login+failed", http.StatusFound)
		return
	}

	redirectURL := fmt.Sprintf("%s/oauth-callback?code=%s", h.frontendURL, tempCode)
	http.Redirect(w, r, redirectURL, http.StatusFound)
}

func (h *AuthHandler) FacebookOAuthRedirect(w http.ResponseWriter, r *http.Request) {
	authURL, err := h.uc.FacebookOAuthURL(r.Context())
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	http.Redirect(w, r, authURL, http.StatusFound)
}

func (h *AuthHandler) FacebookOAuthCallback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")

	if code == "" || state == "" {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "code and state are required"))
		return
	}

	result, err := h.uc.FacebookCallback(r.Context(), code, state)
	if err != nil {
		http.Redirect(w, r, h.frontendURL+"/login?error=Facebook+login+failed", http.StatusFound)
		return
	}

	if result.Code != "" {
		redirectURL := fmt.Sprintf("%s/oauth-callback?code=%s", h.frontendURL, result.Code)
		http.Redirect(w, r, redirectURL, http.StatusFound)
		return
	}

	redirectURL := fmt.Sprintf("%s/oauth-callback?pending_id=%s", h.frontendURL, result.PendingID)
	http.Redirect(w, r, redirectURL, http.StatusFound)
}

func (h *AuthHandler) ExchangeOAuthToken(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Code string `json:"code" validate:"required"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Format input tidak valid"))
		return
	}

	res, err := h.uc.ExchangeOAuthCode(r.Context(), input.Code)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Token exchange success", res)
}

func (h *AuthHandler) FacebookCompleteProfile(w http.ResponseWriter, r *http.Request) {
	var input usecase.FacebookCompleteProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Invalid JSON format"))
		return
	}

	if errs := validator.Validate(input); errs != nil {
		response.ValidationError(w, r, errs)
		return
	}

	res, err := h.uc.FacebookCompleteProfile(r.Context(), input.PendingID, input.Email)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Profile completed and logged in", res)
}

func (h *AuthHandler) LinkProvider(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int64)
	if !ok {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrUnauthorized, "authentication required"))
		return
	}

	provider := chi.URLParam(r, "provider")
	var input struct {
		Code  string `json:"code" validate:"required"`
		State string `json:"state" validate:"required"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Invalid JSON format"))
		return
	}

	if err := h.uc.LinkProvider(r.Context(), userID, provider, input.Code, input.State); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Account linked successfully", nil)
}

func (h *AuthHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var input usecase.ForgotPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Invalid JSON format"))
		return
	}

	_ = h.uc.ForgotPassword(r.Context(), input.Email)
	response.OK(w, r, "OTP code sent to your email", nil)
}

func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var input usecase.ResetPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Invalid JSON format"))
		return
	}

	if errs := validator.Validate(input); errs != nil {
		response.ValidationError(w, r, errs)
		return
	}

	err := h.uc.ResetPassword(r.Context(), input.Email, input.OTP, input.NewPassword)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Password changed successfully", nil)
}

func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	// Baca refresh token dari body ATAU dari httpOnly cookie
	refreshToken := ""
	var input usecase.RefreshRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err == nil && input.RefreshToken != "" {
		refreshToken = input.RefreshToken
	} else if cookie, err := r.Cookie("zaza_refresh"); err == nil {
		refreshToken = cookie.Value
	}

	if refreshToken == "" {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrUnauthorized, "Refresh token is required"))
		return
	}

	res, err := h.uc.RefreshToken(r.Context(), refreshToken)
	if err != nil {
		clearAuthCookies(w)
		response.HandleError(w, r, err)
		return
	}

	// Perbarui cookie dengan access token baru
	setAuthCookies(w, res.AccessToken, "", res.ExpiresIn, 0)

	response.OK(w, r, "Token refreshed successfully", res)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// Baca access token dari header ATAU dari cookie
	accessToken := ""
	if authHeader := r.Header.Get("Authorization"); authHeader != "" {
		accessToken = strings.TrimPrefix(authHeader, "Bearer ")
	} else if cookie, err := r.Cookie("zaza_token"); err == nil {
		accessToken = cookie.Value
	}

	// Baca refresh token dari body ATAU dari cookie
	refreshToken := ""
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err == nil {
		if req.RefreshToken != "" {
			refreshToken = req.RefreshToken
		}
	}
	
	if refreshToken == "" {
		if cookie, err := r.Cookie("zaza_refresh"); err == nil {
			refreshToken = cookie.Value
		}
	}

	// Hapus cookies terlebih dahulu — bahkan jika logout gagal, browser akan bersih
	clearAuthCookies(w)

	if accessToken == "" || refreshToken == "" {
		// Sudah hapus cookie, kembalikan OK
		response.OK(w, r, "Logged out", nil)
		return
	}

	err := h.uc.Logout(r.Context(), accessToken, refreshToken)
	if err != nil {
		// Tetap return OK karena cookie sudah dihapus
		response.OK(w, r, "Logged out (server cleanup failed)", nil)
		return
	}

	response.OK(w, r, "Logged out successfully", nil)
}

func (h *AuthHandler) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	search := q.Get("search")
	role := q.Get("role")
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 { page = 1 }
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 { limit = 50 }
	offset := (page - 1) * limit

	users, total, err := h.uc.GetAllUsers(r.Context(), search, role, limit, offset)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	meta := &response.Meta{Page: page, Limit: limit, Total: total}
	response.OKList(w, r, users, meta)
}

func (h *AuthHandler) RegisterStaff(w http.ResponseWriter, r *http.Request) {
	var input usecase.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Invalid JSON format"))
		return
	}

	err := h.uc.Register(r.Context(), input.Name, input.Email, input.Password, "staff")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.Created(w, r, "Staff registered successfully", nil)
}

func (u *AuthHandler) UpdateUserRole(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	userID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "ID user tidak valid"))
		return
	}

	var req struct {
		Role string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Payload tidak valid"))
		return
	}

	if err := u.uc.UpdateUserRole(r.Context(), userID, req.Role); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "User role updated successfully", nil)
}

func (h *AuthHandler) UpdateUserPermissions(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	userID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "ID user tidak valid"))
		return
	}

	var req struct {
		Permissions []string `json:"permissions"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Payload tidak valid"))
		return
	}

	if err := h.uc.UpdateUserPermissions(r.Context(), userID, req.Permissions); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "User permissions updated successfully", nil)
}

func (h *AuthHandler) UpdateUserStatus(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	userID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "ID user tidak valid"))
		return
	}

	adminID, _ := r.Context().Value(middleware.UserIDKey).(int64)

	var req struct {
		IsActive bool   `json:"is_active"`
		Reason   string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Invalid payload"))
		return
	}

	if err := h.uc.UpdateUserStatus(r.Context(), userID, req.IsActive, req.Reason, adminID); err != nil {
		response.HandleError(w, r, err)
		return
	}

	statusMsg := "Account activated"
	if !req.IsActive { statusMsg = "Account deactivated" }
	response.OK(w, r, statusMsg, nil)
}

func (h *AuthHandler) AdminResetPassword(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	userID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "ID user tidak valid"))
		return
	}

	var req struct {
		NewPassword string `json:"new_password" validate:"required,min=8"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Payload tidak valid"))
		return
	}

	if errs := validator.Validate(req); errs != nil {
		response.ValidationError(w, r, errs)
		return
	}

	if err := h.uc.AdminResetPassword(r.Context(), userID, req.NewPassword); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Password user berhasil direset", nil)
}

func (h *AuthHandler) DeactivateSelf(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int64)
	if !ok {
		response.HandleError(w, r, apperror.ErrUnauthorized)
		return
	}

	if err := h.uc.DeactivateSelf(r.Context(), userID); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Your account has been deactivated. Logging out...", nil)
}

// HIGH-05: Use RemoteAddr for IP. Do NOT trust X-Forwarded-For from clients
// as it can be spoofed. Use X-Real-IP only if behind a trusted reverse proxy.
func (h *AuthHandler) getIP(r *http.Request) string {
	// Only trust RemoteAddr which is set by the TCP connection.
	ip := r.RemoteAddr
	if host, _, err := net.SplitHostPort(ip); err == nil {
		return host
	}
	return ip
}

// SetupMFA generates an MFA secret for the authenticated user and returns it alongside a QR code URL.
func (h *AuthHandler) SetupMFA(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int64)
	if !ok {
		response.HandleError(w, r, apperror.ErrUnauthorized)
		return
	}

	secret, qrcodeURL, err := h.uc.GenerateMFASecret(r.Context(), userID)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "MFA setup initialized", map[string]string{
		"secret":     secret,
		"qrcode_url": qrcodeURL,
	})
}

// VerifyMFA validates the provided 6-digit code against the generated secret and enables MFA.
func (h *AuthHandler) VerifyMFA(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int64)
	if !ok {
		response.HandleError(w, r, apperror.ErrUnauthorized)
		return
	}

	var req struct {
		Code string `json:"code" validate:"required,len=6"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.HandleError(w, r, apperror.WithMessage(apperror.ErrBadRequest, "Invalid JSON format"))
		return
	}

	if errs := validator.Validate(req); errs != nil {
		response.ValidationError(w, r, errs)
		return
	}

	if err := h.uc.VerifyAndEnableMFA(r.Context(), userID, req.Code); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "MFA has been successfully enabled on your account", nil)
}

func (h *AuthHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int64)
	if !ok {
		response.HandleError(w, r, apperror.ErrUnauthorized)
		return
	}

	user, err := h.uc.GetProfile(r.Context(), userID)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.OK(w, r, "Profil berhasil dimuat", user)
}
