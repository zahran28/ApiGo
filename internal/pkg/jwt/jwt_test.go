package jwt_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"zaza/internal/pkg/jwt"
)

func TestReviewToken_Success(t *testing.T) {
	secret := "super-secret"
	userID := int64(42)
	productID := "prod-uuid-123"
	orderID := int64(100)

	// 1. Generate Token
	tokenString, err := jwt.GenerateReviewToken(userID, productID, orderID, secret)
	assert.NoError(t, err)
	assert.NotEmpty(t, tokenString)

	// 2. Validate Token
	claims, err := jwt.ValidateReviewToken(tokenString, secret)
	assert.NoError(t, err)
	assert.NotNil(t, claims)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, productID, claims.ProductID)
	assert.Equal(t, orderID, claims.OrderID)

	// Check Expiration (should be roughly 7 days from now)
	expTime := claims.ExpiresAt.Time
	assert.True(t, expTime.After(time.Now().Add(6*24*time.Hour)), "expiration should be ~7 days")
}

func TestReviewToken_InvalidSecret(t *testing.T) {
	secret := "super-secret"
	wrongSecret := "wrong-secret"

	tokenString, _ := jwt.GenerateReviewToken(1, "prod", 1, secret)

	claims, err := jwt.ValidateReviewToken(tokenString, wrongSecret)
	assert.Error(t, err)
	assert.Nil(t, claims)
}
