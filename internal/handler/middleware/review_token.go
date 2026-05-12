package middleware

import (
	"context"
	"net/http"

	"zaza/internal/pkg/apperror"
	"zaza/internal/pkg/jwt"
	"zaza/internal/pkg/response"
)

// ReviewToken extracts and validates a review JWT from the query param 
// or Authorization header, then attaches claims to the request context.
func ReviewToken(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tokenString := r.URL.Query().Get("token")
			if tokenString == "" {
				response.HandleError(w, r, apperror.New(http.StatusUnauthorized, "UNAUTHORIZED", "missing review token"))
				return
			}

			claims, err := jwt.ValidateReviewToken(tokenString, jwtSecret)
			if err != nil {
				response.HandleError(w, r, apperror.New(http.StatusUnauthorized, "UNAUTHORIZED", "invalid or expired review token"))
				return
			}

			// Add the claims directly to the context
			ctx := context.WithValue(r.Context(), "review_user_id", claims.UserID)
			ctx = context.WithValue(ctx, "review_product_id", claims.ProductID)
			ctx = context.WithValue(ctx, "review_order_id", claims.OrderID)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
