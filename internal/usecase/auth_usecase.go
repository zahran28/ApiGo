package usecase

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"zaza/internal/config"
	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"
	"zaza/internal/domain/usecase"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/db"
	"zaza/internal/pkg/jwt"
	"zaza/internal/pkg/logger"
	"zaza/internal/pkg/mailer"
	"zaza/internal/pkg/password"
	"zaza/internal/pkg/cipher"

	"github.com/pquerna/otp/totp"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/facebook"
	"google.golang.org/api/idtoken"
	googleOAuth2 "golang.org/x/oauth2/google"
)

type authUsecase struct {
	repo           repository.AuthRepository
	rdb            *redis.Client
	mongoClient    *mongo.Client
	jwtSecret      string
	googleClientID string
	googleOAuth    *oauth2.Config
	facebookOAuth  *oauth2.Config
	mailer         mailer.EmailSender
	cfg            *config.Config
}

var oauthHTTPClient = &http.Client{
	Timeout: 10 * time.Second, // HIGH-10: Avoid blocking indefinitely
}

// NewAuthUsecase membuat instance baru authUsecase.
func NewAuthUsecase(
	repo repository.AuthRepository,
	rdb *redis.Client,
	mongoClient *mongo.Client,
	secret string,
	gClientID string,
	mail mailer.EmailSender,
	cfg *config.Config,
) usecase.AuthUsecase {
	googleOAuthCfg := &oauth2.Config{
		ClientID:     cfg.GoogleClientID,
		ClientSecret: cfg.GoogleClientSecret,
		RedirectURL:  cfg.GoogleRedirectURL,
		Scopes:       []string{"openid", "profile", "email"},
		Endpoint:     googleOAuth2.Endpoint,
	}

	facebookOAuthCfg := &oauth2.Config{
		ClientID:     cfg.FacebookAppID,
		ClientSecret: cfg.FacebookAppSecret,
		RedirectURL:  cfg.FacebookRedirectURL,
		Scopes:       []string{"email", "public_profile"},
		Endpoint:     facebook.Endpoint,
	}

	return &authUsecase{
		repo:           repo,
		rdb:            rdb,
		mongoClient:    mongoClient,
		jwtSecret:      secret,
		googleClientID: gClientID,
		googleOAuth:    googleOAuthCfg,
		facebookOAuth:  facebookOAuthCfg,
		mailer:         mail,
		cfg:            cfg,
	}
}

func (u *authUsecase) Register(ctx context.Context, name, email, pw, role string) error {
	exists, err := u.repo.IsEmailExists(ctx, email)
	if err != nil {
		logger.LogSystemError(u.mongoClient, "DATABASE_ERROR", err.Error(), "authUsecase.Register")
		return apperror.WithMessage(apperror.ErrInternalServer, "terjadi kesalahan pada sistem")
	}
	if exists {
		return apperror.WithMessage(apperror.ErrConflict, "email sudah digunakan")
	}

	hashed, err := password.Hash(pw)
	if err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "gagal memproses password")
	}

	newUser := &entity.User{
		Name:         name,
		Email:        email,
		Password:     &hashed,
		Role:         role,
		AuthProvider: "local",
	}

	err = u.repo.CreateUser(ctx, newUser)
	if err != nil {
		logger.LogSystemError(u.mongoClient, "DATABASE_ERROR", err.Error(), "authUsecase.Register:CreateUser")
		return apperror.WithMessage(apperror.ErrInternalServer, "gagal mendaftarkan user")
	}

	return nil
}

func (u *authUsecase) Login(ctx context.Context, email, pw, mfaCode, userAgent, ipAddress string) (*usecase.LoginResponse, error) {
	lockKey := "lockout:" + email
	isLocked, _ := u.rdb.Exists(ctx, lockKey).Result()
	if isLocked == 1 {
		return nil, apperror.WithMessage(apperror.ErrAccountLocked, "akun dikunci sementara karena terlalu banyak percobaan gagal")
	}

	user, err := u.repo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			return nil, apperror.WithMessage(apperror.ErrUnauthorized, "email atau password salah")
		}
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "terjadi gangguan pada layanan kami")
	}

	if user.Password == nil {
		return nil, apperror.WithMessage(apperror.ErrBadRequest,
			fmt.Sprintf("akun ini terdaftar menggunakan %s. Silakan login via %s", user.AuthProvider, user.AuthProvider))
	}

	if !user.IsActive {
		msg := "akun Anda telah dinonaktifkan. Silakan hubungi dukungan pelanggan."
		if user.DeactivationReason != nil && *user.DeactivationReason != "" {
			msg = fmt.Sprintf("Akun Anda dinonaktifkan: %s. Silakan hubungi dukungan.", *user.DeactivationReason)
		}
		return nil, apperror.WithMessage(apperror.ErrUnauthorized, msg)
	}

	if !password.Check(pw, *user.Password) {
		failedKey := "failed_attempts:" + email
		attempts, _ := u.rdb.Incr(ctx, failedKey).Result()
		u.rdb.Expire(ctx, failedKey, 10*time.Minute)

		if attempts >= 5 {
			u.rdb.Set(ctx, lockKey, "true", 30*time.Minute)
			u.rdb.Del(ctx, failedKey)
			return nil, apperror.WithMessage(apperror.ErrAccountLocked, "terlalu banyak percobaan gagal. akun dikunci")
		}
		return nil, apperror.WithMessage(apperror.ErrUnauthorized, "email atau password salah")
	}

	// MFA Enforcement Check
	if user.TOTPEnabled {
		if mfaCode == "" {
			return nil, apperror.New(http.StatusPreconditionRequired, "MFA_REQUIRED", "Please provide the MFA code to continue login")
		}

		decryptedSecret, err := cipher.Decrypt(*user.TOTPSecret, u.cfg.MFAMasterKey)
		if err != nil {
			return nil, apperror.New(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to decrypt MFA secret")
		}

		valid := totp.Validate(mfaCode, decryptedSecret)
		if !valid {
			return nil, apperror.New(http.StatusUnauthorized, "UNAUTHORIZED", "Invalid TOTP code")
		}
	}

	return u.createSession(ctx, user, userAgent, ipAddress)
}

func (u *authUsecase) GoogleLogin(ctx context.Context, googleToken string) (*usecase.LoginResponse, error) {
	payload, err := idtoken.Validate(ctx, googleToken, u.googleClientID)
	if err != nil {
		logger.LogSystemError(u.mongoClient, "GOOGLE_AUTH_ERROR", err.Error(), "authUsecase.GoogleLogin")
		return nil, apperror.WithMessage(apperror.ErrUnauthorized, "autentikasi google gagal atau token kadaluarsa")
	}

	email, _ := payload.Claims["email"].(string)
	name, _ := payload.Claims["name"].(string)
	picture, _ := payload.Claims["picture"].(string)
	googleID := payload.Subject

	return u.upsertGoogleUser(ctx, googleID, name, email, &picture)
}

func (u *authUsecase) GoogleOAuthURL(ctx context.Context) (string, error) {
	state, err := generateSecureState()
	if err != nil {
		return "", apperror.WithMessage(apperror.ErrInternalServer, "gagal menghasilkan state CSRF")
	}

	stateKey := "oauth:state:google:" + state
	if err := u.rdb.Set(ctx, stateKey, "1", 10*time.Minute).Err(); err != nil {
		logger.LogSystemError(u.mongoClient, "REDIS_ERROR", err.Error(), "authUsecase.GoogleOAuthURL")
		return "", apperror.WithMessage(apperror.ErrInternalServer, "gagal menyimpan state OAuth")
	}

	authURL := u.googleOAuth.AuthCodeURL(state, oauth2.AccessTypeOffline)
	return authURL, nil
}

func (u *authUsecase) GoogleCallback(ctx context.Context, code, state string) (string, error) {
	stateKey := "oauth:state:google:" + state
	if err := u.validateAndDeleteState(ctx, stateKey); err != nil {
		return "", err
	}

	token, err := u.googleOAuth.Exchange(ctx, code)
	if err != nil {
		logger.LogSystemError(u.mongoClient, "GOOGLE_TOKEN_EXCHANGE_ERROR", err.Error(), "authUsecase.GoogleCallback")
		return "", apperror.WithMessage(apperror.ErrUnauthorized, "gagal menukar kode otorisasi Google")
	}

	userInfo, err := u.fetchGoogleUserInfo(ctx, token.AccessToken)
	if err != nil {
		return "", err
	}

	email, _ := userInfo["email"].(string)
	name, _ := userInfo["name"].(string)
	picture, _ := userInfo["picture"].(string)
	sub, _ := userInfo["sub"].(string)

	loginRes, err := u.upsertGoogleUser(ctx, sub, name, email, &picture)
	if err != nil {
		return "", err
	}
	return u.generateAndStoreOAuthCode(ctx, loginRes)
}

func (u *authUsecase) FacebookOAuthURL(ctx context.Context) (string, error) {
	state, err := generateSecureState()
	if err != nil {
		return "", apperror.WithMessage(apperror.ErrInternalServer, "gagal menghasilkan state CSRF")
	}

	stateKey := "oauth:state:facebook:" + state
	if err := u.rdb.Set(ctx, stateKey, "1", 10*time.Minute).Err(); err != nil {
		logger.LogSystemError(u.mongoClient, "REDIS_ERROR", err.Error(), "authUsecase.FacebookOAuthURL")
		return "", apperror.WithMessage(apperror.ErrInternalServer, "gagal menyimpan state OAuth")
	}

	authURL := u.facebookOAuth.AuthCodeURL(state)
	return authURL, nil
}

func (u *authUsecase) FacebookCallback(ctx context.Context, code, state string) (*usecase.OAuthCallbackResult, error) {
	stateKey := "oauth:state:facebook:" + state
	if err := u.validateAndDeleteState(ctx, stateKey); err != nil {
		return nil, err
	}

	token, err := u.facebookOAuth.Exchange(ctx, code)
	if err != nil {
		logger.LogSystemError(u.mongoClient, "FACEBOOK_TOKEN_EXCHANGE_ERROR", err.Error(), "authUsecase.FacebookCallback")
		return nil, apperror.WithMessage(apperror.ErrUnauthorized, "gagal menukar kode otorisasi Facebook")
	}

	fbProfile, err := u.fetchFacebookProfile(ctx, token.AccessToken)
	if err != nil {
		return nil, err
	}

	fbID, _ := fbProfile["id"].(string)
	name, _ := fbProfile["name"].(string)
	email, _ := fbProfile["email"].(string)

	var avatarURL *string
	if pic, ok := fbProfile["picture"].(map[string]interface{}); ok {
		if data, ok := pic["data"].(map[string]interface{}); ok {
			if urlStr, ok := data["url"].(string); ok {
				avatarURL = &urlStr
			}
		}
	}

	if email == "" {
		pendingKey := "pending:facebook:" + fbID
		pendingData, _ := json.Marshal(map[string]interface{}{
			"fb_id": fbID, "name": name, "avatar_url": avatarURL,
		})
		u.rdb.Set(ctx, pendingKey, pendingData, 10*time.Minute)

		return &usecase.OAuthCallbackResult{
			PendingID: pendingKey,
			Message:   "Facebook tidak menyertakan email. Harap lengkapi profil Anda.",
		}, nil
	}

	user := &entity.User{
		Name:          name,
		Email:         email,
		FacebookID:    &fbID,
		AuthProvider:  "facebook",
		AvatarURL:     avatarURL,
		EmailVerified: true,
		Role:          "customer",
	}

	if err := u.repo.UpsertOAuthUser(ctx, user); err != nil {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "gagal memproses akun Facebook")
	}

	loginRes, err := u.createSession(ctx, user, "Facebook-OAuth", "0.0.0.0")
	if err != nil {
		return nil, err
	}

	tempCode, err := u.generateAndStoreOAuthCode(ctx, loginRes)
	if err != nil {
		return nil, err
	}

	return &usecase.OAuthCallbackResult{
		Code:    tempCode,
		Message: "Login Facebook berhasil",
	}, nil
}

func (u *authUsecase) FacebookCompleteProfile(ctx context.Context, pendingID, email string) (*usecase.OAuthCallbackResult, error) {
	rawData, err := u.rdb.Get(ctx, pendingID).Result()
	if err != nil {
		return nil, apperror.WithMessage(apperror.ErrBadRequest, "sesi pending tidak ditemukan atau sudah kadaluarsa")
	}
	u.rdb.Del(ctx, pendingID)

	var pendingData map[string]interface{}
	json.Unmarshal([]byte(rawData), &pendingData)

	fbID, _ := pendingData["fb_id"].(string)
	name, _ := pendingData["name"].(string)
	var avatarURL *string
	if uStr, ok := pendingData["avatar_url"].(string); ok && uStr != "" {
		avatarURL = &uStr
	}

	user := &entity.User{
		Name:          name,
		Email:         email,
		FacebookID:    &fbID,
		AuthProvider:  "facebook",
		AvatarURL:     avatarURL,
		EmailVerified: false,
		Role:          "customer",
	}

	if err := u.repo.UpsertOAuthUser(ctx, user); err != nil {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "gagal menyimpan profil")
	}

	dbUser, err := u.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "gagal memuat profil user")
	}

	loginRes, err := u.createSession(ctx, dbUser, "Facebook-OAuth", "0.0.0.0")
	if err != nil {
		return nil, err
	}

	tempCode, err := u.generateAndStoreOAuthCode(ctx, loginRes)
	if err != nil {
		return nil, err
	}

	return &usecase.OAuthCallbackResult{
		Code:    tempCode,
		Message: "Profil berhasil dilengkapi",
	}, nil
}

func (u *authUsecase) LinkProvider(ctx context.Context, userID int64, provider, code, state string) error {
	stateKey := fmt.Sprintf("oauth:state:%s:%s", provider, state)
	if err := u.validateAndDeleteState(ctx, stateKey); err != nil {
		return err
	}

	var token *oauth2.Token
	var err error

	switch provider {
	case "google":
		token, err = u.googleOAuth.Exchange(ctx, code)
	case "facebook":
		token, err = u.facebookOAuth.Exchange(ctx, code)
	default:
		return apperror.WithMessage(apperror.ErrBadRequest, "unknown provider")
	}
	if err != nil {
		return apperror.WithMessage(apperror.ErrUnauthorized, "failed to exchange authorization code")
	}

	var providerID string
	var avatarURL *string

	switch provider {
	case "google":
		info, err := u.fetchGoogleUserInfo(ctx, token.AccessToken)
		if err != nil {
			return err
		}
		providerID, _ = info["sub"].(string)
		if pic, ok := info["picture"].(string); ok {
			avatarURL = &pic
		}
	case "facebook":
		profile, err := u.fetchFacebookProfile(ctx, token.AccessToken)
		if err != nil {
			return err
		}
		providerID, _ = profile["id"].(string)
	}

	if err := u.repo.LinkProvider(ctx, userID, provider, providerID, avatarURL); err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "failed to link account")
	}

	return nil
}

func (u *authUsecase) ForgotPassword(ctx context.Context, email string) error {
	user, err := u.repo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			return nil 
		}
		return apperror.WithMessage(apperror.ErrInternalServer, "internal server error")
	}

	if user.AuthProvider != "local" {
		return apperror.WithMessage(apperror.ErrBadRequest,
			fmt.Sprintf("this account uses %s. Password reset is not available.", user.AuthProvider))
	}

	otp := u.generateRandomOTP(6)
	expiresAt := time.Now().Add(15 * time.Minute)

	err = u.repo.UpdateOTP(ctx, email, otp, expiresAt)
	if err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "failed to process password reset request")
	}

	err = u.mailer.SendOTP(ctx, user.Email, otp)
	if err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "failed to send OTP code to your email")
	}

	return nil
}

func (u *authUsecase) ResetPassword(ctx context.Context, email, otp, newPw string) error {
	// MED-04: OTP Attempt Counter to prevent brute-force (1M combinations)
	attemptsKey := "otp_attempts:" + email
	lockKey := "otp_lock:" + email

	// 1. Check if locked
	isLocked, _ := u.rdb.Get(ctx, lockKey).Result()
	if isLocked != "" {
		return apperror.New(http.StatusForbidden, "ACCOUNT_LOCKED", "Too many failed attempts. Please try again in 30 minutes.")
	}

	user, err := u.repo.GetByEmail(ctx, email)
	if err != nil {
		return apperror.WithMessage(apperror.ErrBadRequest, "invalid request")
	}

	// 2. Validate OTP
	if user.OTPCode == nil || *user.OTPCode != otp {
		// Increment attempts
		count, _ := u.rdb.Incr(ctx, attemptsKey).Result()
		if count == 1 {
			u.rdb.Expire(ctx, attemptsKey, 30*time.Minute)
		}
		
		if count >= 5 {
			u.rdb.Set(ctx, lockKey, "true", 30*time.Minute)
			u.rdb.Del(ctx, attemptsKey)
			return apperror.New(http.StatusForbidden, "ACCOUNT_LOCKED", "Too many failed attempts. Your account is locked for 30 minutes.")
		}
		
		return apperror.WithMessage(apperror.ErrBadRequest, fmt.Sprintf("invalid OTP code. Remaining attempts: %d", int64(5)-count))
	}

	if time.Now().After(*user.OTPExpiresAt) {
		return apperror.WithMessage(apperror.ErrBadRequest, "OTP code has expired")
	}

	// 3. Clear attempts on success
	u.rdb.Del(ctx, attemptsKey)
	u.rdb.Del(ctx, lockKey)

	hashed, err := password.Hash(newPw)
	if err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "gagal memproses password baru")
	}

	return u.repo.ResetPassword(ctx, email, hashed)
}

func (u *authUsecase) RefreshToken(ctx context.Context, refreshToken string) (*usecase.LoginResponse, error) {
	claims, err := jwt.ValidateToken(refreshToken, u.jwtSecret)
	if err != nil {
		return nil, apperror.WithMessage(apperror.ErrInvalidToken, "refresh token tidak valid")
	}

	isValid, _ := u.repo.CheckSession(ctx, claims.UserID, refreshToken)
	if !isValid {
		return nil, apperror.WithMessage(apperror.ErrUnauthorized, "session expired")
	}

	user, err := u.repo.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "gagal mengambil data user")
	}

	// 🔒 Token Rotation: generate token baru, hapus session lama
	// Mencegah permanent token hijacking — stolen token hanya bisa dipakai sekali
	perms := parsePermissions(user.Permissions)
	newAccessToken, _ := jwt.GenerateToken(user.ID, user.Role, perms, u.jwtSecret)
	newRefreshToken, _ := jwt.GenerateRefreshToken(user.ID, u.jwtSecret)

	// MED-V2-08: Align refresh token TTL
	// Hapus session lama dan simpan yang baru secara atomik
	if err := u.repo.SaveSession(ctx, user.ID, newRefreshToken, 7*24*time.Hour, "", ""); err != nil {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "gagal merotasi session")
	}

	return &usecase.LoginResponse{
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken,
		ExpiresIn:    900,
		User:         user,
	}, nil
}

func (u *authUsecase) Logout(ctx context.Context, accessToken, refreshToken string) error {
	// MED-14: Align blacklist TTL with access token expiry (9 hours)
	u.rdb.Set(ctx, "blacklist:"+accessToken, "true", 9*time.Hour)
	return u.repo.DeleteSessionByToken(ctx, refreshToken)
}

func (u *authUsecase) GetProfile(ctx context.Context, userID int64) (*entity.User, error) {
	user, err := u.repo.GetByID(ctx, userID)
	if err != nil {
		if err == db.ErrNotFound {
			return nil, apperror.WithMessage(apperror.ErrNotFound, "user tidak ditemukan")
		}
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "gagal memuat profil")
	}

	if !user.IsActive {
		return nil, apperror.WithMessage(apperror.ErrUnauthorized, "akun Anda dinonaktifkan")
	}

	return user, nil
}

func (u *authUsecase) GetAllUsers(ctx context.Context, search, role string, limit, offset int) ([]entity.User, int64, error) {
	return u.repo.GetAllUsers(ctx, search, role, limit, offset)
}

func (u *authUsecase) UpdateUserRole(ctx context.Context, userID int64, role string) error {
	return u.repo.UpdateUserRole(ctx, userID, role)
}

func (u *authUsecase) UpdateUserPermissions(ctx context.Context, userID int64, permissions []string) error {
	_, err := u.repo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	if err := u.repo.UpdateUserPermissions(ctx, userID, permissions); err != nil {
		return err
	}

	// Session Revocation: force relogin to apply new permissions immediately
	u.rdb.Set(ctx, "force_logout:"+fmt.Sprint(userID), time.Now().Unix(), 7*24*time.Hour)

	return nil
}

func (u *authUsecase) UpdateUserStatus(ctx context.Context, userID int64, isActive bool, reason string, adminID int64) error {
	// 1. Get user data BEFORE update to ensure we have the email
	user, err := u.repo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	var rPtr *string
	if reason != "" {
		rPtr = &reason
	}
	var aPtr *int64
	if adminID != 0 {
		aPtr = &adminID
	}

	// 2. Perform the update
	if err := u.repo.UpdateUserStatus(ctx, userID, isActive, rPtr, aPtr); err != nil {
		return err
	}

	// Session Revocation (Enterprise)
	if !isActive {
		u.rdb.Set(ctx, "force_logout:"+fmt.Sprint(userID), time.Now().Unix(), 7*24*time.Hour)
	}

	// 3. Send appropriate email notification
	if !isActive {
		if errMail := u.mailer.SendAccountDeactivated(ctx, user.Email, reason); errMail != nil {
			logger.LogSystemError(u.mongoClient, "EMAIL_DEACTIVATION_ERROR", fmt.Sprintf("Failed to send deactivation email to %s: %v", user.Email, errMail), "")
		}
	} else {
		if errMail := u.mailer.SendAccountReactivated(ctx, user.Email); errMail != nil {
			logger.LogSystemError(u.mongoClient, "EMAIL_REACTIVATION_ERROR", fmt.Sprintf("Failed to send reactivation email to %s: %v", user.Email, errMail), "")
		}
	}

	return nil
}

func (u *authUsecase) DeactivateSelf(ctx context.Context, userID int64) error {
	// 1. Get user data BEFORE update
	user, err := u.repo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	reason := "Self-deactivated by user"
	if err := u.repo.UpdateUserStatus(ctx, userID, false, &reason, nil); err != nil {
		return err
	}

	// Session Revocation (Enterprise)
	u.rdb.Set(ctx, "force_logout:"+fmt.Sprint(userID), time.Now().Unix(), 7*24*time.Hour)

	// 2. Send email confirmation
	if errMail := u.mailer.SendAccountDeactivatedSelf(ctx, user.Email); errMail != nil {
		logger.LogSystemError(u.mongoClient, "EMAIL_SELF_DEACTIVATION_ERROR", fmt.Sprintf("Failed to send self-deactivation email to %s: %v", user.Email, errMail), "")
	}

	return nil
}

// ============================================================
// HELPERS (INTERNAL)
// ============================================================

func (u *authUsecase) createSession(ctx context.Context, user *entity.User, ua, ip string) (*usecase.LoginResponse, error) {
	perms := parsePermissions(user.Permissions)
	accessToken, err := jwt.GenerateToken(user.ID, user.Role, perms, u.jwtSecret)
	if err != nil {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "failed to generate access token")
	}
	refreshToken, err := jwt.GenerateRefreshToken(user.ID, u.jwtSecret)
	if err != nil {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "failed to generate refresh token")
	}

	// MED-V2-08: Align refresh token TTL
	if err := u.repo.SaveSession(ctx, user.ID, refreshToken, 7*24*time.Hour, ua, ip); err != nil {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "gagal menyimpan session")
	}

	return &usecase.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    900,
		User:         user,
	}, nil
}

func (u *authUsecase) upsertGoogleUser(ctx context.Context, googleID, name, email string, avatarURL *string) (*usecase.LoginResponse, error) {
	user := &entity.User{
		Name:          name,
		Email:         email,
		GoogleID:      &googleID,
		AuthProvider:  "google",
		AvatarURL:     avatarURL,
		EmailVerified: true,
		Role:          "customer",
	}

	if err := u.repo.UpsertOAuthUser(ctx, user); err != nil {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "gagal memproses akun Google")
	}

	dbUser, err := u.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "gagal memuat profil user")
	}

	if !dbUser.IsActive {
		msg := "akun Anda telah dinonaktifkan"
		if dbUser.DeactivationReason != nil && *dbUser.DeactivationReason != "" {
			msg = fmt.Sprintf("Akun Anda dinonaktifkan: %s", *dbUser.DeactivationReason)
		}
		return nil, apperror.WithMessage(apperror.ErrUnauthorized, msg)
	}

	return u.createSession(ctx, dbUser, "Google-OAuth", "0.0.0.0")
}

func (u *authUsecase) validateAndDeleteState(ctx context.Context, stateKey string) error {
	exists, err := u.rdb.Exists(ctx, stateKey).Result()
	if err != nil || exists == 0 {
		return apperror.WithMessage(apperror.ErrBadRequest, "state OAuth tidak valid atau sudah kadaluarsa (kemungkinan CSRF)")
	}
	u.rdb.Del(ctx, stateKey)
	return nil
}

func (u *authUsecase) fetchGoogleUserInfo(ctx context.Context, accessToken string) (map[string]interface{}, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://www.googleapis.com/oauth2/v3/userinfo", nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := oauthHTTPClient.Do(req)
	if err != nil {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "gagal mengambil data profil Google")
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "gagal mengambil data profil Google, status code invalid")
	}

	var info map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&info)
	return info, nil
}

func (u *authUsecase) fetchFacebookProfile(ctx context.Context, accessToken string) (map[string]interface{}, error) {
	apiURL := "https://graph.facebook.com/me?fields=id,name,email,picture"
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)
	resp, err := oauthHTTPClient.Do(req)
	if err != nil {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "gagal mengambil data profil Facebook")
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "gagal mengambil data profil Facebook, status code invalid")
	}

	var profile map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&profile)
	return profile, nil
}

func (u *authUsecase) generateRandomOTP(max int) string {
	const table = "1234567890"
	b := make([]byte, max)
	for i := 0; i < max; i++ {
		for {
			var rb [1]byte
			_, _ = rand.Read(rb[:])
			// Rejection sampling: 256 is not a multiple of 10.
			// 256 / 10 = 25.6. The largest multiple of 10 less than 256 is 250.
			if rb[0] < 250 {
				b[i] = table[rb[0]%10]
				break
			}
		}
	}
	return string(b)
}

func generateSecureState() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

func parsePermissions(raw json.RawMessage) []string {
	var perms []string
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &perms)
	}
	return perms
}

// ============================================================
// MFA (Enterprise Feature)
// ============================================================

func (u *authUsecase) GenerateMFASecret(ctx context.Context, userID int64) (string, string, error) {
	user, err := u.repo.GetByID(ctx, userID)
	if err != nil {
		return "", "", fmt.Errorf("GenerateMFASecret: user not found: %w", err)
	}

	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "ZAZA E-Commerce",
		AccountName: user.Email,
	})
	if err != nil {
		return "", "", fmt.Errorf("GenerateMFASecret: failed to generate totp: %w", err)
	}

	// Encrypt the TOTP secret with our AES Master Key
	encryptedSecret, err := cipher.Encrypt(key.Secret(), u.cfg.MFAMasterKey)
	if err != nil {
		return "", "", fmt.Errorf("GenerateMFASecret: encryption error: %w", err)
	}

	// Update the database with the new encrypted secret but enabled=false
	if err := u.repo.UpdateMFAFields(ctx, userID, &encryptedSecret, false); err != nil {
		return "", "", err
	}

	return key.Secret(), key.URL(), nil
}

func (u *authUsecase) VerifyAndEnableMFA(ctx context.Context, userID int64, code string) error {
	user, err := u.repo.GetByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("VerifyAndEnableMFA: user not found: %w", err)
	}

	if user.TOTPSecret == nil {
		return apperror.New(http.StatusBadRequest, "BAD_REQUEST", "MFA secret not generated yet")
	}

	decryptedSecret, err := cipher.Decrypt(*user.TOTPSecret, u.cfg.MFAMasterKey)
	if err != nil {
		return apperror.New(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to decrypt MFA secret")
	}

	valid := totp.Validate(code, decryptedSecret)
	if !valid {
		return apperror.New(http.StatusUnauthorized, "UNAUTHORIZED", "Invalid TOTP code")
	}

	// Mark as enabled
	return u.repo.UpdateMFAFields(ctx, userID, user.TOTPSecret, true)
}

func (u *authUsecase) VerifyMFALogin(ctx context.Context, email, code, userAgent, ipAddress string) (*usecase.LoginResponse, error) {
	user, err := u.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, apperror.New(http.StatusUnauthorized, "UNAUTHORIZED", "User not found")
	}

	if user.TOTPSecret == nil || !user.TOTPEnabled {
		return nil, apperror.New(http.StatusBadRequest, "BAD_REQUEST", "MFA is not enabled for this user")
	}

	decryptedSecret, err := cipher.Decrypt(*user.TOTPSecret, u.cfg.MFAMasterKey)
	if err != nil {
		return nil, apperror.New(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to decrypt MFA secret")
	}

	valid := totp.Validate(code, decryptedSecret)
	if !valid {
		return nil, apperror.New(http.StatusUnauthorized, "UNAUTHORIZED", "Invalid TOTP code")
	}

	// HIGH-03: TOTP Replay Protection — prevent reuse of the same code within its validity window.
	totpUsedKey := fmt.Sprintf("totp:used:%d:%s", user.ID, code)
	if alreadyUsed, _ := u.rdb.Exists(ctx, totpUsedKey).Result(); alreadyUsed > 0 {
		return nil, apperror.New(http.StatusUnauthorized, "UNAUTHORIZED", "TOTP code already used, please wait for a new code")
	}
	u.rdb.Set(ctx, totpUsedKey, "1", 90*time.Second) // 90s covers clock skew

	return u.createSession(ctx, user, userAgent, ipAddress)
}

func (u *authUsecase) ExchangeOAuthCode(ctx context.Context, code string) (*usecase.LoginResponse, error) {
	// MED-07: Get JWT from Redis using the temp code
	key := "oauth_code:" + code
	tokenData, err := u.rdb.Get(ctx, key).Result()
	if err != nil || tokenData == "" {
		return nil, apperror.New(http.StatusUnauthorized, "INVALID_CODE", "Kode pertukaran tidak valid atau sudah kadaluarsa")
	}

	// Delete immediately after use (single use)
	u.rdb.Del(ctx, key)

	var res usecase.LoginResponse
	if err := json.Unmarshal([]byte(tokenData), &res); err != nil {
		return nil, apperror.WithMessage(apperror.ErrInternalServer, "gagal memproses data token")
	}

	return &res, nil
}

func (u *authUsecase) generateAndStoreOAuthCode(ctx context.Context, res *usecase.LoginResponse) (string, error) {
	code, _ := generateSecureState() // Reusing the state generator for code
	key := "oauth_code:" + code
	data, _ := json.Marshal(res)
	
	if err := u.rdb.Set(ctx, key, string(data), 5*time.Minute).Err(); err != nil {
		return "", apperror.WithMessage(apperror.ErrInternalServer, "gagal menyimpan kode sementara")
	}
	
	return code, nil
}

func (u *authUsecase) DeactivateByEmail(ctx context.Context, email, reason string) error {
	user, err := u.repo.GetByEmail(ctx, email)
	if err != nil {
		return apperror.WithMessage(apperror.ErrNotFound, "user tidak ditemukan")
	}
	reasonPtr := &reason
	return u.repo.UpdateUserStatus(ctx, user.ID, false, reasonPtr, nil)
}

func (u *authUsecase) AdminResetPassword(ctx context.Context, userID int64, newPassword string) error {
	user, err := u.repo.GetByID(ctx, userID)
	if err != nil {
		return apperror.WithMessage(apperror.ErrNotFound, "user tidak ditemukan")
	}

	hashed, err := password.Hash(newPassword)
	if err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "gagal memproses password baru")
	}

	if err := u.repo.ResetPassword(ctx, user.Email, hashed); err != nil {
		return apperror.WithMessage(apperror.ErrInternalServer, "gagal mereset password")
	}

	// Revoke sessions (Force login with new password)
	u.rdb.Set(ctx, "force_logout:"+fmt.Sprint(userID), time.Now().Unix(), 7*24*time.Hour)

	logger.LogSystemError(u.mongoClient, "ADMIN_PASSWORD_RESET", fmt.Sprintf("Admin reset password for user %s", user.Email), "authUsecase.AdminResetPassword")
	return nil
}
