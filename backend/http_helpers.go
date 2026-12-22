package main

import (
	"net/http"

	"github.com/NickyBoy89/sorrel/backend/internal/httpapi"
)

func setCORSHeaders(w http.ResponseWriter) {
	httpapi.SetCORSHeaders(w)
}

// handlePreflight sets the CORS headers and answers preflight requests. It
// returns true when the request has been fully handled.
func handlePreflight(w http.ResponseWriter, r *http.Request) bool {
	return httpapi.HandlePreflight(w, r)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	httpapi.WriteJSON(w, status, value)
}
