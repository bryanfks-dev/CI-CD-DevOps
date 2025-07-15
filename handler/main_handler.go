package handler

import (
	"encoding/json"
	"net/http"
)

// Get is a handler function that responds to HTTP GET requests.
// It returns a JSON response indicating the server is running.
func Get(w http.ResponseWriter, r *http.Request) {
	responseJson := map[string]interface{}{
		"success": true,
		"message": "Service is running",
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(responseJson); err != nil {
		http.Error(w, "Failed to encode response JSON", http.StatusInternalServerError)
	}
}
