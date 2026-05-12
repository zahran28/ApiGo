package middleware

import (
	"bytes"
	"io"
	"net/http"

	"zaza/internal/pkg/logger"
	"zaza/internal/pkg/redact"

	"go.mongodb.org/mongo-driver/mongo"
)

// AdminAudit logs administrative actions to MongoDB.
func AdminAudit(mgo *mongo.Client, dbName string) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get UserID from context (set by Auth middleware)
			var userID int64
			if val, ok := r.Context().Value(UserIDKey).(int64); ok {
				userID = val
			}

			// Capture request body for metadata, only for mutating requests
			var meta map[string]interface{}
			if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch || r.Method == http.MethodDelete {
				meta = make(map[string]interface{})
				meta["method"] = r.Method
				meta["url"] = r.URL.Path
                meta["query"] = r.URL.RawQuery

				// Copy body so we can read it without draining the stream for handlers
				if r.Body != nil {
					bodyBytes, err := io.ReadAll(r.Body)
					if err == nil {
						// we purposefully don't log the entire body if it's too big or binary, but for admin JSON APIs it's fine.
						if len(bodyBytes) < 10000 {
							// MED-12: Redact sensitive fields before logging
							meta["body_preview"] = redact.JSON(string(bodyBytes))
						}
						// Restore the body for next handlers
						r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
					}
				}

				// Get client IP
				ip := r.Header.Get("X-Forwarded-For")
				if ip == "" {
					ip = r.RemoteAddr
				}

				action := r.Method + " " + r.URL.Path
				
				// Log asynchronously
				logger.LogAdminAction(mgo, dbName, userID, action, ip, meta)
			}

			next.ServeHTTP(w, r)
		})
	}
}
