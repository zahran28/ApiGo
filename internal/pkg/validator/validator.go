// Package validator menyediakan fungsi validasi struct menggunakan go-playground/validator.
// Digunakan di semua handler untuk memvalidasi request DTO.
package validator

import (
	"fmt"
	"reflect"
	"strings"
	"unicode"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

func init() {
	// RegisterTagNameFunc allows the validator to use the "json" tag for field names in error messages.
	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})
}

// FieldError merepresentasikan satu error validasi per field untuk response JSON.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidateStruct memvalidasi struct dan mengembalikan error mentah.
func ValidateStruct(s interface{}) error {
	return validate.Struct(s)
}

// Validate memvalidasi struct dan mengembalikan slice FieldError jika ada error.
// Mengembalikan nil jika validasi berhasil — aman untuk langsung dicek di handler.
func Validate(s interface{}) []FieldError {
	err := validate.Struct(s)
	if err == nil {
		return nil
	}

	var fieldErrors []FieldError
	for _, e := range err.(validator.ValidationErrors) {
		fieldErrors = append(fieldErrors, FieldError{
			Field:   e.Field(), // Already returns JSON tag if available due to RegisterTagNameFunc
			Message: formatMessage(e),
		})
	}
	return fieldErrors
}

// toSnakeCase mengkonversi PascalCase/camelCase ke snake_case untuk JSON field name.
func toSnakeCase(s string) string {
	if s == "" {
		return ""
	}
	var res []rune
	for i, r := range s {
		if unicode.IsUpper(r) {
			if i > 0 && (unicode.IsLower(rune(s[i-1])) || (i+1 < len(s) && unicode.IsLower(rune(s[i+1])))) {
				res = append(res, '_')
			}
			res = append(res, unicode.ToLower(r))
		} else {
			res = append(res, r)
		}
	}
	return string(res)
}

// formatMessage menghasilkan pesan error yang human-readable berdasarkan tag validasi.
func formatMessage(e validator.FieldError) string {
	fieldName := e.Field()
	switch e.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", fieldName)
	case "email":
		return "must be a valid email address"
	case "min":
		return fmt.Sprintf("must be at least %s characters", e.Param())
	case "max":
		return fmt.Sprintf("must be at most %s characters", e.Param())
	case "len":
		return fmt.Sprintf("must be exactly %s characters", e.Param())
	case "gt":
		return fmt.Sprintf("must be greater than %s", e.Param())
	case "gte":
		return fmt.Sprintf("must be greater than or equal to %s", e.Param())
	default:
		return fmt.Sprintf("failed on '%s' validation", e.Tag())
	}
}
