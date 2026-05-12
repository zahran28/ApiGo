package repository

import (
	"context"
	"time"

	"zaza/internal/domain/entity"
)

// AuthRepository mendefinisikan kontrak akses data untuk autentikasi dan manajemen user.
type AuthRepository interface {
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
	GetByGoogleID(ctx context.Context, googleID string) (*entity.User, error)
	GetByFacebookID(ctx context.Context, facebookID string) (*entity.User, error)
	GetByID(ctx context.Context, id int64) (*entity.User, error)
	CreateUser(ctx context.Context, u *entity.User) error
	UpsertOAuthUser(ctx context.Context, u *entity.User) error
	IsEmailExists(ctx context.Context, email string) (bool, error)
	UpdateOTP(ctx context.Context, email, otp string, expiresAt time.Time) error
	ResetPassword(ctx context.Context, email, hashedPassword string) error
	LinkProvider(ctx context.Context, userID int64, provider, providerID string, avatarURL *string) error
	SaveSession(ctx context.Context, userID int64, refreshToken string, duration time.Duration, userAgent, ipAddress string) error
	CheckSession(ctx context.Context, userID int64, token string) (bool, error)
	DeleteSessionByToken(ctx context.Context, refreshToken string) error
	UpdateUserBasicInfo(ctx context.Context, userID int64, name string, phone *string) error

	// Admin & User Management
	GetAllUsers(ctx context.Context, search, role string, limit, offset int) ([]entity.User, int64, error)
	GetUsersByFilter(ctx context.Context, filter map[string]interface{}) ([]entity.User, error)
	UpdateUserRole(ctx context.Context, userID int64, role string) error
	UpdateUserPermissions(ctx context.Context, userID int64, permissions []string) error
	UpdateUserStatus(ctx context.Context, userID int64, isActive bool, reason *string, deactivatedBy *int64) error
	UpdateMFAFields(ctx context.Context, userID int64, secret *string, enabled bool) error

	// CountStats returns total users, customers, and staff/admins.
	CountStats(ctx context.Context) (total, customers, staffs int64, err error)
}
