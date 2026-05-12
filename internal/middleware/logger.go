package middleware

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	"zaza/internal/pkg/logger"

	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"go.mongodb.org/mongo-driver/mongo"
)



// Logger middleware mencatat request/response dengan structured logging.
// Mendukung request_id dari chi middleware dan logging ke MongoDB.
func Logger(mgo *mongo.Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// ⚡ WS-BYPASS (HI-17): Bypass response wrapping for WebSockets
			// WebSocket upgrading requires the original http.ResponseWriter to implement http.Hijacker.
			// Wrapping it in WrapResponseWriter can break this.
			if strings.HasPrefix(r.URL.Path, "/ws/") {
				next.ServeHTTP(w, r)
				return
			}

			start := time.Now()

			// Ambil Request ID dari chi middleware
			requestID := chimiddleware.GetReqID(r.Context())

			wrapped := chimiddleware.NewWrapResponseWriter(w, r.ProtoMajor)
			next.ServeHTTP(wrapped, r)

			latencyMs := float64(time.Since(start).Nanoseconds()) / 1e6

			// Structured logging ke stdout
			slog.Info("HTTP Request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", wrapped.Status(),
				"latency_ms", latencyMs,
				"request_id", requestID,
				"ip", r.RemoteAddr,
			)

			// Async logging ke MongoDB
			go logger.LogActivity(mgo, "zaza_logs", 0, "HTTP_REQUEST", map[string]interface{}{
				"request_id": requestID,
				"method":     r.Method,
				"path":       r.URL.Path,
				"status":     wrapped.Status(),
				"latency_ms": latencyMs,
				"ip":         r.RemoteAddr,
			})
		})
	}
}
