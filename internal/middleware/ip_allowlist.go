package middleware

import (
	"log/slog"
	"net/http"
	"strings"

	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/response"
)

// IPAllowlist protects admin routes by ensuring the request comes from an allowed IP.
func IPAllowlist(allowlist string) func(http.Handler) http.Handler {
	// Parse the comma-separated list into a map for fast lookup
	allowedIPs := make(map[string]bool)
	if allowlist != "" {
		ips := strings.Split(allowlist, ",")
		for _, ip := range ips {
			ip = strings.TrimSpace(ip)
			if ip != "" {
				allowedIPs[ip] = true
			}
		}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// If allowlist is completely empty, it means feature is inactive.
			if len(allowedIPs) == 0 {
				next.ServeHTTP(w, r)
				return
			}

			// Get client IP
			clientIP := r.RemoteAddr
			if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
				clientIP = strings.Split(forwarded, ",")[0]
			}
			clientIP = strings.TrimSpace(clientIP)

			// Simple strip port if exists (e.g. 192.168.1.1:1234 -> 192.168.1.1)
			if colonIdx := strings.LastIndex(clientIP, ":"); colonIdx != -1 {
				// but check if it's not IPv6
				if !strings.Contains(clientIP, "]") {
					clientIP = clientIP[:colonIdx]
				}
			}

			if !allowedIPs[clientIP] {
				slog.Warn("Admin access denied due to IP not in allowlist", "ip", clientIP, "path", r.URL.Path)
				response.HandleError(w, r, apperror.New(http.StatusForbidden, "FORBIDDEN", "access denied: unauthorized IP address"))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
