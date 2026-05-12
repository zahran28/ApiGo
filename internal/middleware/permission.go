package middleware

import (
	"net/http"
	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/response"
)

// HasPermission memastikan user memiliki permission yang sesuai.
// Middleware ini membaca UserPermsKey dari context.
func HasPermission(requiredPerm string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			
			// Jika admin (superadmin), bypass
			userRole, ok := r.Context().Value(UserRoleKey).(string)
			if ok && userRole == "admin" {
				next.ServeHTTP(w, r)
				return
			}
			
			perms, ok := r.Context().Value(UserPermsKey).([]string)
			if !ok {
				response.HandleError(w, r, apperror.WithMessage(apperror.ErrForbidden, "Anda tidak memiliki izin (Permission Null)"))
				return
			}

			hasPerm := false
			for _, p := range perms {
				if p == requiredPerm || p == "all" {
					hasPerm = true
					break
				}
			}

			if !hasPerm {
				response.HandleError(w, r, apperror.WithMessage(apperror.ErrForbidden, "Anda tidak memiliki izin akses ke modul ini ("+requiredPerm+")"))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
