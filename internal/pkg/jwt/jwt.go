// Package jwt menyediakan fungsi untuk generate dan validasi JSON Web Token.
// Access token berlaku 15 menit, refresh token berlaku 7 hari.
package jwt

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims menyimpan data user di dalam JWT access token.
type Claims struct {
	UserID      int64    `json:"user_id"`
	Role        string   `json:"role"`
	Permissions []string `json:"permissions,omitempty"`
	jwt.RegisteredClaims
}

// GenerateToken membuat access token JWT baru dengan expiry 15 menit.
// Token berisi UserID, Role, dan Permissions untuk otorisasi di middleware (PII removed for security - HIGH-13).
func GenerateToken(userID int64, role string, permissions []string, secret string) (string, error) {
	claims := Claims{
		UserID:      userID,
		Role:        role,
		Permissions: permissions,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// GenerateRefreshToken membuat refresh token JWT baru dengan expiry 7 hari.
// Refresh token juga menyimpan UserID agar bisa divalidasi saat token rotation.
func GenerateRefreshToken(userID int64, secret string) (string, error) {
	claims := Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// ValidateToken memvalidasi token string dan mengembalikan Claims jika valid.
// Mengembalikan error jika token expired, malformed, atau signature tidak cocok.
func ValidateToken(tokenString string, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, err
}

// ReviewClaims stores data for a product review token
type ReviewClaims struct {
	UserID    int64  `json:"user_id"`
	ProductID string `json:"product_id"`
	OrderID   int64  `json:"order_id"`
	jwt.RegisteredClaims
}

// GenerateReviewToken creates a token valid for 7 days
func GenerateReviewToken(userID int64, productID string, orderID int64, secret string) (string, error) {
	claims := ReviewClaims{
		UserID:    userID,
		ProductID: productID,
		OrderID:   orderID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// ValidateReviewToken memvalidasi token review dan mengembalikan ReviewClaims jika valid.
func ValidateReviewToken(tokenString string, secret string) (*ReviewClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &ReviewClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*ReviewClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, err
}
