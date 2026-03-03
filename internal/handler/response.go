package handler

import (
	"encoding/json"
	"net/http"
)

// ErrorResponse is the standard error response shape.
type ErrorResponse struct {
	Error   string `json:"error"`
	Details any    `json:"details,omitempty"`
}

// RespondError writes a JSON error response.
func RespondError(w http.ResponseWriter, status int, msg string, details ...any) {
	resp := ErrorResponse{Error: msg}
	if len(details) > 0 && details[0] != nil {
		resp.Details = details[0]
	}
	RespondJSON(w, status, resp)
}

// RespondJSON writes a JSON response.
func RespondJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		// If encoding fails, we've already written the status header so just log
		_ = err
	}
}
