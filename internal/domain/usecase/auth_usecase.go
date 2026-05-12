package usecase

import (
	"context"
	"zaza/internal/domain/entity"
)

// ============================================================
// REQUEST DTOs
// ============================================================

type RegisterRequest struct {
	Name     string `json:"name" validate:"required,min=3,max=50"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
	MFACode  string `json:"mfa_code"`
}

type GoogleLoginRequest struct {
	GoogleToken string `json:"google_token" validate:"required"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email"`
}

type ResetPasswordRequest struct {
	Email       string `json:"email" validate:"required,email"`
	OTP         string `json:"otp" validate:"required,len=6"`
	NewPassword string `json:"new_password" validate:"required,min=8"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type FacebookCompleteProfileRequest struct {
	PendingID string `json:"pending_id" validate:"required"`
	Email     string `json:"email" validate:"required,email"`
}

// ============================================================
// RESPONSE DTOs
// ============================================================

type LoginResponse struct {
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	ExpiresIn    int          `json:"expires_in"`
	User         *entity.User `json:"user,omitempty"`
}

type OAuthRedirectResponse struct {
	AuthURL string `json:"auth_url"`
}

type OAuthCallbackResult struct {
	Token     *LoginResponse `json:"token,omitempty"`
	PendingID string         `json:"pending_id,omitempty"`
	Code      string         `json:"code,omitempty"`
	Message   string         `json:"message,omitempty"`
}

// ============================================================
// USECASE INTERFACE
// ============================================================

type AuthUsecase interface {
	Register(ctx context.Context, name, email, pw, role string) error
	Login(ctx context.Context, email, pw, mfaCode, userAgent, ipAddress string) (*LoginResponse, error)
	ForgotPassword(ctx context.Context, email string) error
	ResetPassword(ctx context.Context, email, otp, newPw string) error
	RefreshToken(ctx context.Context, refreshToken string) (*LoginResponse, error)
	Logout(ctx context.Context, accessToken, refreshToken string) error
	GetProfile(ctx context.Context, userID int64) (*entity.User, error)

	GoogleLogin(ctx context.Context, googleToken string) (*LoginResponse, error)
	GoogleOAuthURL(ctx context.Context) (string, error)
	GoogleCallback(ctx context.Context, code, state string) (string, error)

	FacebookOAuthURL(ctx context.Context) (string, error)
	FacebookCallback(ctx context.Context, code, state string) (*OAuthCallbackResult, error)
	FacebookCompleteProfile(ctx context.Context, pendingID, email string) (*OAuthCallbackResult, error)

	ExchangeOAuthCode(ctx context.Context, code string) (*LoginResponse, error)

	LinkProvider(ctx context.Context, userID int64, provider, code, state string) error

	// Admin & User Management
	GetAllUsers(ctx context.Context, search, role string, limit, offset int) ([]entity.User, int64, error)
	DeactivateByEmail(ctx context.Context, email, reason string) error
	UpdateUserRole(ctx context.Context, userID int64, role string) error
	UpdateUserPermissions(ctx context.Context, userID int64, permissions []string) error
	UpdateUserStatus(ctx context.Context, userID int64, isActive bool, reason string, adminID int64) error
	DeactivateSelf(ctx context.Context, userID int64) error
	AdminResetPassword(ctx context.Context, userID int64, newPassword string) error

	// MFA
	GenerateMFASecret(ctx context.Context, userID int64) (string, string, error) // Returns secret and qrcode URL
	VerifyAndEnableMFA(ctx context.Context, userID int64, code string) error
	VerifyMFALogin(ctx context.Context, email, code, userAgent, ipAddress string) (*LoginResponse, error)
}
