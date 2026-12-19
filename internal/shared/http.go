package shared

import (
	"encoding/json"
	"log"
	"net/http"
)

func HTTPResJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Println("JSON encode error:", err)
	}
}
