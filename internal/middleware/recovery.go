package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/logger"
	"zaza/internal/pkg/response"

	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"go.mongodb.org/mongo-driver/mongo"
)

// Recovery menangkap panic agar server tidak mati dan mencatatnya ke MongoDB.
func Recovery(mgo *mongo.Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					requestID := chimiddleware.GetReqID(r.Context())
					stack := string(debug.Stack())

					// Log ke terminal dengan structured logging
					slog.Error("PANIC recovered",
						"request_id", requestID,
						"path", r.URL.Path,
						"error", err,
						"stack", stack,
					)

					// Log ke MongoDB untuk monitoring
					errorInfo := map[string]interface{}{
						"request_id": requestID,
						"path":       r.URL.Path,
						"error":      err,
					}
					logger.LogSystemError(mgo, "PANIC_RECOVERY", errorInfo, stack)

					// Return JSON error response to client
					response.HandleError(w, r, apperror.ErrInternalServer)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
