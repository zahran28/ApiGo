package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/jwt"
	"zaza/internal/pkg/response"

	"github.com/redis/go-redis/v9"
)

// ContextKey adalah tipe kustom untuk key di context, menghindari collision dengan string literal.
type ContextKey string

const (
	// UserIDKey adalah context key untuk menyimpan user ID dari JWT.
	UserIDKey ContextKey = "user_id"
	// UserRoleKey adalah context key untuk menyimpan role user dari JWT.
	UserRoleKey ContextKey = "user_role"
	// UserPermsKey adalah context key untuk menyimpan array permissions dari JWT.
	UserPermsKey ContextKey = "user_permissions"
)

// extractToken mengambil JWT dari Authorization header ATAU dari httpOnly cookie "zaza_token".
// Prioritas: Authorization Bearer header > cookie.
func extractToken(r *http.Request) string {
	// 1. Coba dari Authorization header dulu
	authHeader := r.Header.Get("Authorization")
	if authHeader != "" {
		parts := strings.Split(authHeader, " ")
		if len(parts) == 2 && parts[0] == "Bearer" && parts[1] != "" {
			// Jika token bukan placeholder, gunakan header
			if parts[1] != "__cookie__" {
				return parts[1]
			}
		}
	}

	// 2. Fallback ke httpOnly cookie
	if cookie, err := r.Cookie("zaza_token"); err == nil && cookie.Value != "" {
		return cookie.Value
	}

	return ""
}

// Auth membuat middleware autentikasi JWT.
// Middleware ini memvalidasi Bearer token atau cookie "zaza_token", mengecek blacklist di Redis,
// dan menyimpan user_id serta user_role ke context.
func Auth(rdb *redis.Client, secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := extractToken(r)
			if token == "" {
				response.HandleError(w, r, apperror.WithMessage(apperror.ErrUnauthorized, "Missing authorization token"))
				return
			}

			// Cek blacklist di Redis sebelum validasi JWT (lebih efisien)
			blacklisted, err := rdb.Exists(r.Context(), "blacklist:"+token).Result()
			if err == nil && blacklisted > 0 {
				response.HandleError(w, r, apperror.WithMessage(apperror.ErrUnauthorized, "Token is invalidated. Please login again."))
				return
			}

			claims, err := jwt.ValidateToken(token, secret)
			if err != nil {
				response.HandleError(w, r, apperror.WithMessage(apperror.ErrInvalidToken, "Invalid or expired token"))
				return
			}

			// Force Logout Check (Session Revocation)
			if forceLogoutStr, err := rdb.Get(r.Context(), "force_logout:"+fmt.Sprint(claims.UserID)).Result(); err == nil {
				forceLogoutTime, _ := strconv.ParseInt(forceLogoutStr, 10, 64)
				if claims.IssuedAt != nil && claims.IssuedAt.Time.Unix() <= forceLogoutTime {
					// Token was issued before the force logout event
					response.HandleError(w, r, apperror.WithMessage(apperror.ErrUnauthorized, "Your session has been terminated by an administrator. Please login again."))
					return
				}
			}

			ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
			ctx = context.WithValue(ctx, UserRoleKey, claims.Role)
			ctx = context.WithValue(ctx, UserPermsKey, claims.Permissions)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// OptionalAuth mencoba memvalidasi token JWT jika ada, namun tidak akan memblokir
// request jika token tidak ada atau tidak valid. Berguna untuk Cart/Guest Checkout.
func OptionalAuth(rdb *redis.Client, secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := extractToken(r)
			if token != "" {
				blacklisted, err := rdb.Exists(r.Context(), "blacklist:"+token).Result()
				if err == nil && blacklisted == 0 {
					if claims, err := jwt.ValidateToken(token, secret); err == nil {
						ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
						ctx = context.WithValue(ctx, UserRoleKey, claims.Role)
						ctx = context.WithValue(ctx, UserPermsKey, claims.Permissions)
						r = r.WithContext(ctx)
					}
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}
