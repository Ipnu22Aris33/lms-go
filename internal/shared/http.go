package shared

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

type ErrorResponse struct {
	Message string `json:"message"`
}

func HTTPResJSON(w http.ResponseWriter, status int, data any) {

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	err := json.NewEncoder(w).Encode(data)
	if err != nil {
		log.Println("JSON encode error:", err)
	}
}

func HTTPResError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	message := "Internal server error"

	switch {
	case errors.Is(err, ErrNotFound):
		status = http.StatusNotFound
		message = "Data not found"

	case errors.Is(err, ErrAlreadyExists):
		status = http.StatusConflict
		message = "Data already exists"

	case errors.Is(err, ErrInvalidInput):
		status = http.StatusBadRequest
		message = "Invalid input"

	case errors.Is(err, ErrUnauthorized):
		status = http.StatusUnauthorized
		message = "Unauthorized"

	case errors.Is(err, ErrForbidden):
		status = http.StatusForbidden
		message = "Forbidden"
	}

	HTTPResJSON(w, status, ErrorResponse{
		Message: message,
	})
}
