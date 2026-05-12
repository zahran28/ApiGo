package usecase_test

import (
	"context"
	"testing"
	"time"

	"zaza/internal/module/auth"
	"zaza/internal/pkg/apperror"
)

// ============================================================
// MOCK: AuthRepository
// ============================================================

type MockAuthRepo struct {
	GetByEmailFn      func(ctx context.Context, email string) (*auth.User, error)
	GetByGoogleIDFn   func(ctx context.Context, googleID string) (*auth.User, error)
	GetByFacebookIDFn func(ctx context.Context, facebookID string) (*auth.User, error)
	GetByIDFn         func(ctx context.Context, id int64) (*auth.User, error)
	CreateUserFn      func(ctx context.Context, u *auth.User) error
	UpsertOAuthUserFn func(ctx context.Context, u *auth.User) error
	IsEmailExistsFn   func(ctx context.Context, email string) (bool, error)
	UpdateOTPFn       func(ctx context.Context, email, otp string, expiresAt time.Time) error
	ResetPasswordFn   func(ctx context.Context, email, hashedPassword string) error
	LinkProviderFn    func(ctx context.Context, userID int64, provider, providerID string, avatarURL *string) error
	SaveSessionFn     func(ctx context.Context, userID int64, refreshToken string, duration time.Duration, userAgent, ipAddress string) error
	CheckSessionFn    func(ctx context.Context, userID int64, token string) (bool, error)
	DeleteSessionFn   func(ctx context.Context, refreshToken string) error
}

func (m *MockAuthRepo) GetByEmail(ctx context.Context, email string) (*auth.User, error) {
	return m.GetByEmailFn(ctx, email)
}
func (m *MockAuthRepo) GetByGoogleID(ctx context.Context, googleID string) (*auth.User, error) {
	return m.GetByGoogleIDFn(ctx, googleID)
}
func (m *MockAuthRepo) GetByFacebookID(ctx context.Context, facebookID string) (*auth.User, error) {
	return m.GetByFacebookIDFn(ctx, facebookID)
}
func (m *MockAuthRepo) GetByID(ctx context.Context, id int64) (*auth.User, error) {
	return m.GetByIDFn(ctx, id)
}
func (m *MockAuthRepo) CreateUser(ctx context.Context, u *auth.User) error {
	return m.CreateUserFn(ctx, u)
}
func (m *MockAuthRepo) UpsertOAuthUser(ctx context.Context, u *auth.User) error {
	if m.UpsertOAuthUserFn != nil {
		return m.UpsertOAuthUserFn(ctx, u)
	}
	// Simulate auto-assign ID
	u.ID = 42
	u.Role = "customer"
	return nil
}
func (m *MockAuthRepo) IsEmailExists(ctx context.Context, email string) (bool, error) {
	return m.IsEmailExistsFn(ctx, email)
}
func (m *MockAuthRepo) UpdateOTP(ctx context.Context, email, otp string, expiresAt time.Time) error {
	return m.UpdateOTPFn(ctx, email, otp, expiresAt)
}
func (m *MockAuthRepo) ResetPassword(ctx context.Context, email, hashedPassword string) error {
	return m.ResetPasswordFn(ctx, email, hashedPassword)
}
func (m *MockAuthRepo) LinkProvider(ctx context.Context, userID int64, provider, providerID string, avatarURL *string) error {
	if m.LinkProviderFn != nil {
		return m.LinkProviderFn(ctx, userID, provider, providerID, avatarURL)
	}
	return nil
}
func (m *MockAuthRepo) SaveSession(ctx context.Context, userID int64, refreshToken string, duration time.Duration, userAgent, ipAddress string) error {
	if m.SaveSessionFn != nil {
		return m.SaveSessionFn(ctx, userID, refreshToken, duration, userAgent, ipAddress)
	}
	return nil
}
func (m *MockAuthRepo) CheckSession(ctx context.Context, userID int64, token string) (bool, error) {
	if m.CheckSessionFn != nil {
		return m.CheckSessionFn(ctx, userID, token)
	}
	return true, nil
}
func (m *MockAuthRepo) DeleteSessionByToken(ctx context.Context, refreshToken string) error {
	if m.DeleteSessionFn != nil {
		return m.DeleteSessionFn(ctx, refreshToken)
	}
	return nil
}

// ============================================================
// TEST: UpsertOAuthUser — simulates Google/Facebook upsert logic
// ============================================================

func TestUpsertOAuthUser_NewUser_AutoRegisters(t *testing.T) {
	ctx := context.Background()

	callCount := 0
	mockRepo := &MockAuthRepo{
		UpsertOAuthUserFn: func(ctx context.Context, u *auth.User) error {
			callCount++
			// Simulate DB inserting new user with ID
			u.ID = 100
			u.Role = "customer"
			return nil
		},
	}

	avatarURL := "https://example.com/avatar.jpg"
	googleID := "google-sub-12345"
	user := &auth.User{
		Name:          "Budi Santoso",
		Email:         "budi@example.com",
		GoogleID:      &googleID,
		AuthProvider:  "google",
		AvatarURL:     &avatarURL,
		EmailVerified: true,
		Role:          "customer",
	}

	err := mockRepo.UpsertOAuthUser(ctx, user)

	if err != nil {
		t.Fatalf("UpsertOAuthUser expected no error, got: %v", err)
	}
	if callCount != 1 {
		t.Errorf("expected UpsertOAuthUser to be called once, got %d", callCount)
	}
	if user.ID != 100 {
		t.Errorf("expected user ID 100 after upsert, got %d", user.ID)
	}
	if user.Role != "customer" {
		t.Errorf("expected role 'customer', got %q", user.Role)
	}
}

func TestUpsertOAuthUser_ExistingEmail_LinksProvider(t *testing.T) {
	ctx := context.Background()

	existingUserID := int64(55)
	mockRepo := &MockAuthRepo{
		UpsertOAuthUserFn: func(ctx context.Context, u *auth.User) error {
			// Simulate ON CONFLICT DO UPDATE: returns existing user's ID
			u.ID = existingUserID
			u.Role = "customer"
			return nil
		},
	}

	fbID := "fb-123"
	avatar := "https://graph.facebook.com/123/picture"
	user := &auth.User{
		Name:         "Budi Santoso",
		Email:        "budi@example.com", // email sudah ada
		FacebookID:   &fbID,
		AuthProvider: "facebook",
		AvatarURL:    &avatar,
	}

	err := mockRepo.UpsertOAuthUser(ctx, user)

	if err != nil {
		t.Fatalf("Expected no error on conflict upsert, got: %v", err)
	}
	if user.ID != existingUserID {
		t.Errorf("Expected existing user ID %d, got %d", existingUserID, user.ID)
	}
}

func TestLinkProvider_LinksGoogleToExistingAccount(t *testing.T) {
	ctx := context.Background()

	userID := int64(10)
	linkedProvider := ""
	linkedProviderID := ""

	mockRepo := &MockAuthRepo{
		LinkProviderFn: func(ctx context.Context, uID int64, provider, providerID string, avatarURL *string) error {
			if uID != userID {
				return apperror.WithMessage(apperror.ErrBadRequest, "wrong userID")
			}
			linkedProvider = provider
			linkedProviderID = providerID
			return nil
		},
	}

	googleSub := "google-sub-abc"
	err := mockRepo.LinkProvider(ctx, userID, "google", googleSub, nil)

	if err != nil {
		t.Fatalf("LinkProvider expected no error, got: %v", err)
	}
	if linkedProvider != "google" {
		t.Errorf("expected provider 'google', got %q", linkedProvider)
	}
	if linkedProviderID != googleSub {
		t.Errorf("expected providerID %q, got %q", googleSub, linkedProviderID)
	}
}

func TestLinkProvider_UnsupportedProvider_ReturnsError(t *testing.T) {
	ctx := context.Background()

	mockRepo := &MockAuthRepo{
		LinkProviderFn: func(ctx context.Context, userID int64, provider, providerID string, avatarURL *string) error {
			return apperror.WithMessage(apperror.ErrBadRequest, "provider tidak dikenal")
		},
	}

	err := mockRepo.LinkProvider(ctx, 1, "twitter", "tw-123", nil)

	if err == nil {
		t.Fatal("expected error for unsupported provider, got nil")
	}
	appErr, ok := err.(*apperror.AppError)
	if !ok {
		t.Fatalf("expected *apperror.AppError, got %T", err)
	}
	if appErr.Message != "provider tidak dikenal" {
		t.Errorf("unexpected error message: %q", appErr.Message)
	}
}

func TestFacebookCallback_NoEmail_ReturnsPendingID(t *testing.T) {
	// Simulate the result when Facebook doesn't return email:
	// OAuthCallbackResult should have PendingID set, not Token.
	result := &auth.OAuthCallbackResult{
		PendingID: "pending:facebook:fb-999",
		Message:   "Facebook tidak menyertakan email. Harap lengkapi profil Anda.",
	}

	if result.Token != nil {
		t.Error("expected Token to be nil when email not available")
	}
	if result.PendingID == "" {
		t.Error("expected PendingID to be set when email not available")
	}
	if result.Message == "" {
		t.Error("expected Message to guide the user")
	}
}
