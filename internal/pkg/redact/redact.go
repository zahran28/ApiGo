package redact

import (
	"encoding/json"
	"strings"
)

// SensitiveFields are keys that should be redacted from logs.
var SensitiveFields = []string{
	"password",
	"password_confirmation",
	"new_password",
	"old_password",
	"token",
	"access_token",
	"refresh_token",
	"otp",
	"pin",
	"cvv",
	"credit_card",
	"card_number",
}

// JSON redact sensitive fields from a JSON string.
func JSON(input string) string {
	if input == "" {
		return ""
	}

	var data interface{}
	if err := json.Unmarshal([]byte(input), &data); err != nil {
		return input // Not a valid JSON, return as is
	}

	redactedData := redactRecursive(data)
	
	bytes, err := json.Marshal(redactedData)
	if err != nil {
		return input
	}
	
	return string(bytes)
}

func redactRecursive(data interface{}) interface{} {
	switch v := data.(type) {
	case map[string]interface{}:
		newMap := make(map[string]interface{})
		for k, val := range v {
			if isSensitive(k) {
				newMap[k] = "[REDACTED]"
			} else {
				newMap[k] = redactRecursive(val)
			}
		}
		return newMap
	case []interface{}:
		newSlice := make([]interface{}, len(v))
		for i, val := range v {
			newSlice[i] = redactRecursive(val)
		}
		return newSlice
	default:
		return v
	}
}

func isSensitive(key string) bool {
	key = strings.ToLower(key)
	for _, f := range SensitiveFields {
		if strings.Contains(key, f) {
			return true
		}
	}
	return false
}
