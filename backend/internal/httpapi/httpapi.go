package httpapi

import (
	"encoding/json"
	log "log/slog"
	"net/http"
)

// SetCORSHeaders applies the headers shared by the public API routes.
func SetCORSHeaders(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
}

// HandlePreflight sets CORS headers and answers OPTIONS requests. It reports
// whether the request has been fully handled.
func HandlePreflight(w http.ResponseWriter, r *http.Request) bool {
	SetCORSHeaders(w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return true
	}
	return false
}

// WriteJSON writes a JSON response with the supplied status code.
func WriteJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Error("error encoding JSON response", "error", err)
	}
}
