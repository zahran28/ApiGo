package middleware

import (
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/response"

	"github.com/redis/go-redis/v9"
)

// getRealIP mengambil alamat IP asli dari request.
// Mengutamakan RemoteAddr daripada X-Forwarded-For untuk keamanan jika tidak di belakang trusted proxy (HIGH-12).
func getRealIP(r *http.Request) string {
	// RemoteAddr biasanya berisi host:port
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}

// CRIT-V2-03: Atomic Lua script for rate limiting.
// Increments the counter and sets TTL in a single atomic operation,
// preventing the race condition where INCR succeeds but EXPIRE never executes.
const luaRateLimit = `
local count = redis.call('INCR', KEYS[1])
if count == 1 then
    redis.call('EXPIRE', KEYS[1], ARGV[1])
end
return count
`

// RateLimit middleware membatasi request per IP.
// Menggunakan Redis Lua script untuk atomic increment + expire (CRIT-V2-03).
func RateLimit(rdb *redis.Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// ⚡ WS-BYPASS: WebSocket connections are long-running and should not be restricted by req/s rate limits during handshake
			if strings.HasPrefix(r.URL.Path, "/ws/") {
				next.ServeHTTP(w, r)
				return
			}

			ip := getRealIP(r)

			if rdb != nil {
				key := fmt.Sprintf("ratelimit:global:%s:%d", ip, time.Now().Unix()/1) // 1s window
				count, err := rdb.Eval(r.Context(), luaRateLimit, []string{key}, 2).Int64()
				if err != nil {
					// On Redis failure, log warning and fail-open (allow request) to prevent blocking
					// legitimate users during Redis outages, rather than falling back to an unscaled
					// in-memory map which acts unpredictably in distributed setups (MED-V2-06).
					fmt.Printf("Rate limit redis eval err: %v\n", err)
				} else if count > 20 { // 20 req/s
					response.HandleError(w, r, apperror.WithMessage(apperror.ErrTooManyRequests, "Too many requests, slow down!"))
					return
				}
			} else {
				// No redis configured
				response.HandleError(w, r, apperror.WithMessage(apperror.ErrInternalServer, "Rate limiter not configured"))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// StrictRateLimit middleware membatasi request sensitif (auth) ke 5 req/menit per IP.
// Menggunakan Redis Lua script untuk atomic increment + expire (CRIT-V2-03).
func StrictRateLimit(rdb *redis.Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := getRealIP(r)

			if rdb != nil {
				key := fmt.Sprintf("ratelimit:strict:%s:%d", ip, time.Now().Unix()/60) // 1m window
				count, err := rdb.Eval(r.Context(), luaRateLimit, []string{key}, 60).Int64()
				if err != nil {
					// On Redis failure, fail-open for auth is risky but here we will fail closed
					response.HandleError(w, r, apperror.WithMessage(apperror.ErrInternalServer, "Authentication rate limiter unavailable"))
					return
				} else if count > 5 { // 5 req/min
					response.HandleError(w, r, apperror.WithMessage(apperror.ErrTooManyRequests, "Too many requests. Please wait before trying again."))
					return
				}
			} else {
				// Fallback to in-memory
				response.HandleError(w, r, apperror.WithMessage(apperror.ErrInternalServer, "Rate limiter not configured"))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
