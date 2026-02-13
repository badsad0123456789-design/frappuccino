package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// respondJSON sends a JSON response with the given status code
func respondJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

// respondError sends a JSON error response
func respondError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}

// extractID extracts an integer ID from a URL path
// Example: extractID("/orders/123", "/orders/") returns 123
func extractID(path, prefix string) (int, error) {
	// Remove the prefix
	idStr := strings.TrimPrefix(path, prefix)

	// Remove any trailing slashes or additional path segments
	idStr = strings.Split(idStr, "/")[0]

	// Convert to integer
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return 0, err
	}

	return id, nil
}

// parseFloat parses a string to float64, returns 0 if empty or invalid
func parseFloat(s string) float64 {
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
func parseInt(s string) int {
	if s == "" {
		return 0
	}
	i, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return i
}
