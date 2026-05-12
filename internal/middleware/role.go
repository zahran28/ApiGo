package middleware

import (
	"net/http"

	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/response"
)

// RoleMiddleware mengecek apakah user_role dari context termasuk dalam daftar role yang diizinkan.
// Harus dipasang setelah Auth middleware agar context sudah berisi UserRoleKey.
func RoleMiddleware(allowedRoles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userRole, ok := r.Context().Value(UserRoleKey).(string)

			if !ok || userRole == "" {
				response.HandleError(w, r, apperror.WithMessage(apperror.ErrForbidden, "Akses Ditolak: Role tidak ditemukan"))
				return
			}

			isAllowed := false
			for _, role := range allowedRoles {
				if userRole == role {
					isAllowed = true
					break
				}
			}

			if !isAllowed {
				response.HandleError(w, r, apperror.WithMessage(apperror.ErrForbidden, "Akses Ditolak: Anda tidak memiliki izin untuk halaman ini"))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
