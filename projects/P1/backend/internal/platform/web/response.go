
package web

import (
	"encoding/json"
	"log"
	"net/http"
)

// Respond converts a Go value to JSON and sends it to the client.
func Respond(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if data != nil {
		if err := json.NewEncoder(w).Encode(data); err != nil {
			log.Printf("ERROR: Respond - failed to encode data: %v", err)
			// Fallback error response if encoding fails
			http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		}
	}
}

// RespondError sends an error message as JSON to the client.
func RespondError(w http.ResponseWriter, message string, statusCode int) {
	Respond(w, map[string]string{"error": message}, statusCode)
}
