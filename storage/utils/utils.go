package utils

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// respondJSON sends a JSON response with the given status code
func RespondJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

// respondError sends a JSON error response
func RespondError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}

// extractID extracts an integer ID from a URL path
// Example: extractID("/orders/123", "/orders/") returns 123
func ExtractID(path string, prefix string) string {
	return strings.TrimPrefix(path, prefix)
}

// parseFloat parses a string to float64, returns 0 if empty or invalid
func ParseFloat(s string) float64 {
	if s == "" {
		return 0
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return f
}

// parseInt parses a string to int, returns 0 if empty or invalid
func ParseInt(s string) int {
	if s == "" {
		return 0
	}
	i, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return i
}
