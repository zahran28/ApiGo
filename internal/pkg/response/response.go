// Package response provides standardized JSON output helpers for all ZAZA API endpoints.
// All responses follow a minimal, enterprise-grade structure:
//
//	Success:    { "data": {} }  or  { "message": "...", "data": {} }
//	List:       { "data": [], "meta": { "page": 1, "limit": 10, "total": 100 } }
//	Error:      { "error": { "code": "...", "message": "..." } }
//	Validation: { "error": { "code": "VALIDATION_ERROR", "message": "...", "fields": {} } }
//
// HTTP status codes are communicated via response headers only — never duplicated in the body.
package response

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"zaza/internal/pkg/apperror"
)

// ─── Response Body Shapes ───────────────────────────────────────────────────

// SuccessResponse is the standard wrapper for successful API responses.
// Message is omitted for plain GET responses; included for create/update operations.
type SuccessResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data"`
	Meta    *Meta       `json:"meta,omitempty"`
}

// Meta contains pagination information for list endpoints.
type Meta struct {
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
	Total int64 `json:"total"`
}

// ErrorResponse is the standard wrapper for all error API responses.
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail carries the machine-readable error code and human-readable message.
// Fields is populated only for validation errors.
type ErrorDetail struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

// ─── Success Helpers ─────────────────────────────────────────────────────────

// OK sends HTTP 200 with a data payload.
// Pass an empty message ("") to omit it from the response body.
func OK(w http.ResponseWriter, r *http.Request, message string, data interface{}) {
	writeSuccess(w, r, http.StatusOK, message, data, nil)
}

// Created sends HTTP 201 with a message and the newly created resource.
func Created(w http.ResponseWriter, r *http.Request, message string, data interface{}) {
	writeSuccess(w, r, http.StatusCreated, message, data, nil)
}

// NoContent sends HTTP 204 with no body (used for DELETE operations).
func NoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

// OKList sends HTTP 200 with a paginated list payload and metadata.
func OKList(w http.ResponseWriter, r *http.Request, data interface{}, meta *Meta) {
	writeSuccess(w, r, http.StatusOK, "", data, meta)
}

// ─── Error Helpers ───────────────────────────────────────────────────────────

// HandleError maps an error to the appropriate HTTP status and error JSON response.
// If the error is an *apperror.AppError, its HTTPCode and Code fields are used.
// Any other error type falls back to 500 Internal Server Error.
func HandleError(w http.ResponseWriter, r *http.Request, err error) {
	var appErr *apperror.AppError
	if errors.As(err, &appErr) {
		writeError(w, r, appErr.HTTPCode, appErr.Code, appErr.Message, nil)
		return
	}
	// Do not expose internal error details to the client.
	writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred", nil)
}

// ValidationError sends HTTP 422 with per-field validation error details.
// The fields argument should be a map of field name → error message.
func ValidationError(w http.ResponseWriter, r *http.Request, fields interface{}) {
	// Normalize fields to map[string]string for a consistent JSON shape.
	normalized := normalizeFields(fields)
	msg := "invalid request data"
	if len(normalized) > 0 {
		var msgs []string
		for k, v := range normalized {
			msgs = append(msgs, k+": "+v)
		}
		msg += " - " + strings.Join(msgs, ", ")
	}
	writeError(w, r, http.StatusUnprocessableEntity, "VALIDATION_ERROR", msg, normalized)
}

// ─── Utility ─────────────────────────────────────────────────────────────────

// ParseJSON decodes the request body into v. Returns an error if decoding fails.
func ParseJSON(r *http.Request, v interface{}) error {
	return json.NewDecoder(r.Body).Decode(v)
}

// ─── Internal Writers ────────────────────────────────────────────────────────

func writeSuccess(w http.ResponseWriter, r *http.Request, statusCode int, message string, data interface{}, meta *Meta) {
	setHeaders(w, r, statusCode)

	resp := SuccessResponse{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    meta,
	}
	json.NewEncoder(w).Encode(resp)
}

func writeError(w http.ResponseWriter, r *http.Request, statusCode int, code, message string, fields map[string]string) {
	setHeaders(w, r, statusCode)

	resp := ErrorResponse{
		Error: ErrorDetail{
			Code:    code,
			Message: message,
			Fields:  fields,
		},
	}
	json.NewEncoder(w).Encode(resp)
}

// setHeaders sets Content-Type and the optional X-Request-ID header, then writes the status code.
func setHeaders(w http.ResponseWriter, r *http.Request, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
}

// fieldErrorItem matches the shape returned by zaza/internal/pkg/validator.Validate().
type fieldErrorItem interface {
	GetField() string
	GetMessage() string
}

// normalizeFields converts arbitrary validation error types to map[string]string.
// Supports:
//   - map[string]string
//   - map[string]interface{}
//   - []any slice where each element has a `Field` and `Message` string field
//     (compatible with validator.FieldError and similar structs).
//
// Falls back to nil for unrecognized types.
func normalizeFields(v interface{}) map[string]string {
	if v == nil {
		return nil
	}

	switch typed := v.(type) {
	case map[string]string:
		return typed

	case map[string]interface{}:
		out := make(map[string]string, len(typed))
		for k, val := range typed {
			if s, ok := val.(string); ok {
				out[k] = s
			}
		}
		return out

	default:
		// Handle []struct{ Field, Message string } returned by validator.Validate()
		// using reflection-free JSON round-trip for maximum compatibility.
		data, err := json.Marshal(v)
		if err != nil {
			return nil
		}

		// Try array of {field, message} objects first
		var items []struct {
			Field   string `json:"field"`
			Message string `json:"message"`
		}
		if err := json.Unmarshal(data, &items); err == nil && len(items) > 0 {
			out := make(map[string]string, len(items))
			for _, item := range items {
				out[item.Field] = item.Message
			}
			return out
		}

		// Try plain map
		var m map[string]string
		if err := json.Unmarshal(data, &m); err == nil {
			return m
		}

		return nil
	}
}
