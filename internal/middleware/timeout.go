package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"
)

func Timeout(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Bypass timeout for long-running or external API intensive paths (HIGH-04)
		if strings.HasPrefix(r.URL.Path, "/ws/") ||
			strings.Contains(r.URL.Path, "/checkout/payment") ||
			strings.Contains(r.URL.Path, "/shipping-label") {
			next.ServeHTTP(w, r)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
