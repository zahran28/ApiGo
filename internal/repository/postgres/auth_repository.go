package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	"zaza/internal/pkg/cipher"
	"zaza/internal/pkg/db"
)

type authRepository struct {
	db *sql.DB
}

// NewAuthRepository membuat instance baru authRepository dengan PostgreSQL.
func NewAuthRepository(database *sql.DB) repository.AuthRepository {
	return &authRepository{db: database}
}

func (r *authRepository) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	var u entity.User
	var permissionsRaw *[]byte // nullable intermediary for JSONB NULL
	query := `
		SELECT id, name, phone, email, password, role, google_id, facebook_id, auth_provider, 
		       avatar_url, email_verified, otp_code, otp_expires_at, is_active, permissions, created_at, updated_at
		FROM users WHERE email = $1`
	row := r.db.QueryRowContext(ctx, query, email)

	err := db.ScanRow(row,
		&u.ID, &u.Name, &u.Phone, &u.Email, &u.Password, &u.Role,
		&u.GoogleID, &u.FacebookID, &u.AuthProvider,
		&u.AvatarURL, &u.EmailVerified,
		&u.OTPCode, &u.OTPExpiresAt, &u.IsActive, &permissionsRaw, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("authRepository.GetByEmail: %w", err)
	}
	if permissionsRaw != nil {
		u.Permissions = *permissionsRaw
	}

	// Decrypt PII
	key := os.Getenv("PII_MASTER_KEY")
	if key != "" && u.Phone != nil && *u.Phone != "" {
		if dec, err := cipher.Decrypt(*u.Phone, key); err == nil {
			u.Phone = &dec
		}
	}

	return &u, nil
}

func (r *authRepository) GetByGoogleID(ctx context.Context, googleID string) (*entity.User, error) {
	var u entity.User
	query := `SELECT id, name, email, role, is_active FROM users WHERE google_id = $1`
	row := r.db.QueryRowContext(ctx, query, googleID)

	err := db.ScanRow(row, &u.ID, &u.Name, &u.Email, &u.Role, &u.IsActive)
	if err != nil {
		return nil, fmt.Errorf("authRepository.GetByGoogleID: %w", err)
	}
	return &u, nil
}

func (r *authRepository) GetByFacebookID(ctx context.Context, facebookID string) (*entity.User, error) {
	var u entity.User
	query := `SELECT id, name, email, role, is_active FROM users WHERE facebook_id = $1`
	row := r.db.QueryRowContext(ctx, query, facebookID)

	err := db.ScanRow(row, &u.ID, &u.Name, &u.Email, &u.Role, &u.IsActive)
	if err != nil {
		return nil, fmt.Errorf("authRepository.GetByFacebookID: %w", err)
	}
	return &u, nil
}

func (r *authRepository) GetByID(ctx context.Context, id int64) (*entity.User, error) {
	var u entity.User
	var permissionsRaw *[]byte
	query := `SELECT id, name, phone, email, role, auth_provider, permissions, is_active FROM users WHERE id = $1`
	row := r.db.QueryRowContext(ctx, query, id)

	if err := db.ScanRow(row, &u.ID, &u.Name, &u.Phone, &u.Email, &u.Role, &u.AuthProvider, &permissionsRaw, &u.IsActive); err != nil {
		return nil, fmt.Errorf("authRepository.GetByID: %w", err)
	}
	if permissionsRaw != nil {
		u.Permissions = *permissionsRaw
	}

	// Decrypt PII data since we are using raw SQL (bypasses GORM hooks)
	key := os.Getenv("PII_MASTER_KEY")
	if key != "" && u.Phone != nil && *u.Phone != "" {
		if dec, err := cipher.Decrypt(*u.Phone, key); err == nil {
			u.Phone = &dec
		}
	}

	return &u, nil
}

func (r *authRepository) CreateUser(ctx context.Context, u *entity.User) error {
	query := `
		INSERT INTO users (name, email, password, role, google_id, facebook_id, auth_provider, avatar_url, email_verified, is_active)
		VALUES ($1, $2, $3, $4::user_role, $5, $6, $7::auth_provider_type, $8, $9, $10)
		RETURNING id`

	provider := u.AuthProvider
	if provider == "" {
		provider = "local"
	}

	err := r.db.QueryRowContext(ctx, query,
		u.Name, u.Email, u.Password, u.Role,
		u.GoogleID, u.FacebookID,
		provider, u.AvatarURL, u.EmailVerified, true,
	).Scan(&u.ID)
	if err != nil {
		return fmt.Errorf("authRepository.CreateUser: %w", err)
	}
	u.IsActive = true // Sync entity
	return nil
}

func (r *authRepository) UpsertOAuthUser(ctx context.Context, u *entity.User) error {
	provider := u.AuthProvider
	if provider == "" {
		provider = "local"
	}

	query := `
		INSERT INTO users (name, email, password, role, google_id, facebook_id, auth_provider, avatar_url, email_verified, is_active)
		VALUES ($1, $2, NULL, 'customer'::user_role, $3, $4, $5::auth_provider_type, $6, $7, true)
		ON CONFLICT (email) DO UPDATE SET
			google_id    = COALESCE(EXCLUDED.google_id, users.google_id),
			facebook_id  = COALESCE(EXCLUDED.facebook_id, users.facebook_id),
			avatar_url   = COALESCE(EXCLUDED.avatar_url, users.avatar_url),
			email_verified = EXCLUDED.email_verified
		RETURNING id, role, phone`

	err := r.db.QueryRowContext(ctx, query,
		u.Name, u.Email, u.GoogleID, u.FacebookID,
		provider, u.AvatarURL, u.EmailVerified,
	).Scan(&u.ID, &u.Role, &u.Phone)
	if err != nil {
		return fmt.Errorf("authRepository.UpsertOAuthUser: %w", err)
	}

	// Decrypt PII
	key := os.Getenv("PII_MASTER_KEY")
	if key != "" && u.Phone != nil && *u.Phone != "" {
		if dec, err := cipher.Decrypt(*u.Phone, key); err == nil {
			u.Phone = &dec
		}
	}

	return nil
}

func (r *authRepository) IsEmailExists(ctx context.Context, email string) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`
	err := r.db.QueryRowContext(ctx, query, email).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("authRepository.IsEmailExists: %w", err)
	}
	return exists, nil
}

func (r *authRepository) UpdateOTP(ctx context.Context, email, otp string, expiresAt time.Time) error {
	query := `UPDATE users SET otp_code = $1, otp_expires_at = $2 WHERE email = $3`
	_, err := r.db.ExecContext(ctx, query, otp, expiresAt, email)
	if err != nil {
		return fmt.Errorf("authRepository.UpdateOTP: %w", err)
	}
	return nil
}

func (r *authRepository) ResetPassword(ctx context.Context, email, hashedPassword string) error {
	query := `UPDATE users SET password = $1, otp_code = NULL, otp_expires_at = NULL WHERE email = $2`
	_, err := r.db.ExecContext(ctx, query, hashedPassword, email)
	if err != nil {
		return fmt.Errorf("authRepository.ResetPassword: %w", err)
	}
	return nil
}

func (r *authRepository) LinkProvider(ctx context.Context, userID int64, provider, providerID string, avatarURL *string) error {
	var query string
	switch provider {
	case "google":
		query = `UPDATE users SET google_id = $1, avatar_url = COALESCE($2, avatar_url) WHERE id = $3`
	case "facebook":
		query = `UPDATE users SET facebook_id = $1, avatar_url = COALESCE($2, avatar_url) WHERE id = $3`
	default:
		return fmt.Errorf("authRepository.LinkProvider: unsupported provider %q", provider)
	}
	_, err := r.db.ExecContext(ctx, query, providerID, avatarURL, userID)
	if err != nil {
		return fmt.Errorf("authRepository.LinkProvider: %w", err)
	}
	return nil
}

func (r *authRepository) SaveSession(ctx context.Context, userID int64, refreshToken string, duration time.Duration, userAgent, ipAddress string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("authRepository.SaveSession: begin tx: %w", err)
	}

	queryDelete := `DELETE FROM user_sessions WHERE user_id = $1`
	if _, err = tx.ExecContext(ctx, queryDelete, userID); err != nil {
		tx.Rollback()
		return fmt.Errorf("authRepository.SaveSession: delete old session: %w", err)
	}

	queryInsert := `INSERT INTO user_sessions (user_id, refresh_token, expires_at, user_agent, ip_address)
					VALUES ($1, $2, $3, $4, $5)`

	expiresAt := time.Now().Add(duration)
	if _, err = tx.ExecContext(ctx, queryInsert, userID, refreshToken, expiresAt, userAgent, ipAddress); err != nil {
		tx.Rollback()
		return fmt.Errorf("authRepository.SaveSession: insert session: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("authRepository.SaveSession: commit: %w", err)
	}
	return nil
}

func (r *authRepository) CheckSession(ctx context.Context, userID int64, token string) (bool, error) {
	var dbToken string
	query := `SELECT refresh_token FROM user_sessions
			  WHERE user_id = $1 AND refresh_token = $2 AND expires_at > NOW()
			  LIMIT 1`

	row := r.db.QueryRowContext(ctx, query, userID, token)
	err := db.ScanRow(row, &dbToken)

	if err != nil {
		if err == db.ErrNotFound {
			return false, nil
		}
		return false, fmt.Errorf("authRepository.CheckSession: %w", err)
	}
	return true, nil
}

func (r *authRepository) DeleteSessionByToken(ctx context.Context, refreshToken string) error {
	query := `DELETE FROM user_sessions WHERE refresh_token = $1`
	_, err := r.db.ExecContext(ctx, query, refreshToken)
	if err != nil {
		return fmt.Errorf("authRepository.DeleteSessionByToken: %w", err)
	}
	return nil
}

func (r *authRepository) GetAllUsers(ctx context.Context, search, role string, limit, offset int) ([]entity.User, int64, error) {
	var users []entity.User
	var total int64

	countQuery := `SELECT COUNT(*) FROM users WHERE 1=1`
	baseQuery := `SELECT id, name, email, role, auth_provider, is_active, created_at
		FROM users WHERE 1=1`

	var args []interface{}
	i := 1

	if search != "" {
		condition := fmt.Sprintf(" AND (name ILIKE $%d OR email ILIKE $%d)", i, i+1)
		countQuery += condition
		baseQuery += condition
		args = append(args, "%"+search+"%", "%"+search+"%")
		i += 2
	}
	if role != "" && role != "all" {
		condition := fmt.Sprintf(" AND role = $%d", i)
		countQuery += condition
		baseQuery += condition
		args = append(args, role)
		i++
	}

	_ = r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)

	if limit <= 0 {
		limit = 50
	}
	baseQuery += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", i, i+1)
	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, baseQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("authRepository.GetAllUsers: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var u entity.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.AuthProvider, &u.IsActive, &u.CreatedAt); err != nil {
			continue
		}
		users = append(users, u)
	}
	return users, total, nil
}

func (r *authRepository) GetUsersByFilter(ctx context.Context, filter map[string]interface{}) ([]entity.User, error) {
	var users []entity.User
	query := `SELECT id, name, email, role, is_active FROM users WHERE 1=1`
	var args []interface{}
	i := 1

	if role, ok := filter["role"]; ok && role != "" && role != "all" {
		query += fmt.Sprintf(" AND role = $%d", i)
		args = append(args, role)
		i++
	}

	if isActive, ok := filter["is_active"]; ok {
		query += fmt.Sprintf(" AND is_active = $%d", i)
		args = append(args, isActive)
		i++
	}

	rowsResult, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("authRepository.GetUsersByFilter: %w", err)
	}
	defer rowsResult.Close()

	for rowsResult.Next() {
		var u entity.User
		if err := rowsResult.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.IsActive); err != nil {
			continue
		}
		users = append(users, u)
	}
	return users, nil
}

func (r *authRepository) UpdateUserRole(ctx context.Context, userID int64, role string) error {
	query := `UPDATE users SET role = $1::user_role, updated_at = NOW() WHERE id = $2`
	_, err := r.db.ExecContext(ctx, query, role, userID)
	if err != nil {
		return fmt.Errorf("authRepository.UpdateUserRole: %w", err)
	}
	return nil
}

func (r *authRepository) UpdateUserPermissions(ctx context.Context, userID int64, permissions []string) error {
	permsJSON, err := json.Marshal(permissions)
	if err != nil {
		return fmt.Errorf("authRepository.UpdateUserPermissions: marshal: %w", err)
	}

	query := `UPDATE users SET permissions = $1, updated_at = NOW() WHERE id = $2`
	_, err = r.db.ExecContext(ctx, query, permsJSON, userID)
	if err != nil {
		return fmt.Errorf("authRepository.UpdateUserPermissions: %w", err)
	}
	return nil
}

func (r *authRepository) UpdateUserStatus(ctx context.Context, userID int64, isActive bool, reason *string, deactivatedBy *int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("authRepository.UpdateUserStatus: begin tx: %w", err)
	}

	query := `UPDATE users SET is_active = $1, deactivation_reason = $2, deactivated_by = $3, updated_at = NOW() WHERE id = $4`
	if _, err := tx.ExecContext(ctx, query, isActive, reason, deactivatedBy, userID); err != nil {
		tx.Rollback()
		return fmt.Errorf("authRepository.UpdateUserStatus: update: %w", err)
	}

	// If deactivating, kill all active sessions
	if !isActive {
		queryDelete := `DELETE FROM user_sessions WHERE user_id = $1`
		if _, err := tx.ExecContext(ctx, queryDelete, userID); err != nil {
			tx.Rollback()
			return fmt.Errorf("authRepository.UpdateUserStatus: delete sessions: %w", err)
		}
	}

	return tx.Commit()
}

func (r *authRepository) UpdateMFAFields(ctx context.Context, userID int64, secret *string, enabled bool) error {
	query := `UPDATE users SET totp_secret = $1, totp_enabled = $2, updated_at = NOW() WHERE id = $3`
	_, err := r.db.ExecContext(ctx, query, secret, enabled, userID)
	if err != nil {
		return fmt.Errorf("authRepository.UpdateMFAFields: %w", err)
	}
	return nil
}
func (r *authRepository) CountStats(ctx context.Context) (total, customers, staffs int64, err error) {
	// 1. Total Users
	queryTotal := `SELECT COUNT(*) FROM users`
	if err = r.db.QueryRowContext(ctx, queryTotal).Scan(&total); err != nil {
		return
	}

	// 2. Customers
	queryCustomers := `SELECT COUNT(*) FROM users WHERE role = 'customer'`
	if err = r.db.QueryRowContext(ctx, queryCustomers).Scan(&customers); err != nil {
		return
	}

	// 3. Staff & Admin
	queryStaffs := `SELECT COUNT(*) FROM users WHERE role IN ('staff', 'admin')`
	if err = r.db.QueryRowContext(ctx, queryStaffs).Scan(&staffs); err != nil {
		return
	}

	return
}

func (r *authRepository) UpdateUserBasicInfo(ctx context.Context, userID int64, name string, phone *string) error {
	query := `UPDATE users SET name = $1, phone = $2, updated_at = NOW() WHERE id = $3`
	_, err := r.db.ExecContext(ctx, query, name, phone, userID)
	if err != nil {
		return fmt.Errorf("authRepository.UpdateUserBasicInfo: %w", err)
	}
	return nil
}
