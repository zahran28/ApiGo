package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

// RequestIDKey digunakan oleh chi middleware, kita definisikan di sini
// sebagai typed context key agar aman dari collision.
type requestIDKey string

const reqIDKey requestIDKey = "requestId"

// RequestID middleware menggenerate UUID unik per request dan menyimpannya
// di header response dan context.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := uuid.New().String()

		// Set di header response agar client tahu ID-nya
		w.Header().Set("X-Request-ID", id)

		// Masukkan ke context agar bisa diambil di Service/Repo
		ctx := context.WithValue(r.Context(), reqIDKey, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
