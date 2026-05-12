// Package apperror menyediakan typed error handling untuk seluruh aplikasi ZAZA.
// Semua error di service/repository harus menggunakan tipe AppError
// agar handler bisa menentukan HTTP status code secara konsisten.
package apperror

import "net/http"

// AppError adalah tipe error standar enterprise.
// HTTPCode menentukan status code HTTP, Code adalah kode unik string,
// dan Message adalah pesan yang aman ditampilkan ke client.
type AppError struct {
	HTTPCode int    `json:"-"`
	Code     string `json:"code"`
	Message  string `json:"message"`
	Err      error  `json:"-"`
}

// Error mengimplementasikan interface error.
func (e *AppError) Error() string { return e.Message }

// Unwrap mengimplementasikan errors.Unwrap untuk error chaining.
func (e *AppError) Unwrap() error { return e.Err }

// New membuat AppError baru tanpa underlying error.
func New(httpCode int, code, message string) *AppError {
	return &AppError{HTTPCode: httpCode, Code: code, Message: message}
}

// Wrap membuat AppError baru dengan underlying error untuk debugging.
func Wrap(httpCode int, code, message string, err error) *AppError {
	return &AppError{HTTPCode: httpCode, Code: code, Message: message, Err: err}
}

// WithMessage membuat salinan AppError predefined dengan pesan kustom.
func WithMessage(base *AppError, message string) *AppError {
	return &AppError{
		HTTPCode: base.HTTPCode,
		Code:     base.Code,
		Message:  message,
		Err:      base.Err,
	}
}

// Predefined errors — gunakan ini di semua modul untuk konsistensi.
var (
	ErrUnauthorized      = New(http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized access")
	ErrForbidden         = New(http.StatusForbidden, "FORBIDDEN", "access forbidden")
	ErrNotFound          = New(http.StatusNotFound, "NOT_FOUND", "resource not found")
	ErrBadRequest        = New(http.StatusBadRequest, "BAD_REQUEST", "invalid request")
	ErrConflict          = New(http.StatusConflict, "CONFLICT", "resource already exists")
	ErrInternalServer    = New(http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
	ErrInsufficientStock = New(http.StatusUnprocessableEntity, "INSUFFICIENT_STOCK", "insufficient stock")
	ErrPaymentFailed     = New(http.StatusUnprocessableEntity, "PAYMENT_FAILED", "payment processing failed")
	ErrTokenExpired      = New(http.StatusUnauthorized, "TOKEN_EXPIRED", "token has expired")
	ErrInvalidToken      = New(http.StatusUnauthorized, "INVALID_TOKEN", "invalid token")
	ErrValidation        = New(http.StatusBadRequest, "VALIDATION_ERROR", "validation failed")
	ErrTooManyRequests   = New(http.StatusTooManyRequests, "TOO_MANY_REQUESTS", "too many requests")
	ErrAccountLocked     = New(http.StatusForbidden, "ACCOUNT_LOCKED", "account temporarily locked")
	ErrCartEmpty         = New(http.StatusBadRequest, "CART_EMPTY", "cart is empty")
)
