package shared

import (
	"encoding/json"
	"net/http"
)

type ErrorResponse struct {
	Message string `json:"message"`
}

func HTTPResJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func HTTPResError(w http.ResponseWriter, status int, message string) {
	HTTPResJSON(w, status, ErrorResponse{Message: message})
}
