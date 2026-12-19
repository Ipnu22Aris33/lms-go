package shared

import (
    "errors"
    "net/http"
)

type SuccessResponse struct {
    Message string `json:"message"`
    Data    any    `json:"data"`
}

type ErrorResponse struct {
    ErrorType string            `json:"error_type"`
    Message   string            `json:"message"`
    Errors    map[string]string `json:"errors,omitempty"`
}

func HTTPResSuccess(w http.ResponseWriter, status int, message string, data any) {
    HTTPResJSON(w, status, SuccessResponse{
        Message: message,
        Data:    data,
    })
}

func HTTPResError(w http.ResponseWriter, err error) {
    status := http.StatusInternalServerError

    res := ErrorResponse{
        ErrorType: "INTERNAL_SERVER_ERROR",
        Message:   "Internal server error",
    }

    switch {
    case errors.Is(err, ErrNotFound):
        status = http.StatusNotFound
        res.ErrorType = "NOT_FOUND"
        res.Message = "Data not found"

    case errors.Is(err, ErrAlreadyExists):
        status = http.StatusConflict
        res.ErrorType = "ALREADY_EXISTS"
        res.Message = "Data already exists"

    case errors.Is(err, ErrInvalidInput):
        status = http.StatusBadRequest
        res.ErrorType = "INVALID_INPUT"
        res.Message = "Invalid input"

    case errors.Is(err, ErrUnauthorized):
        status = http.StatusUnauthorized
        res.ErrorType = "UNAUTHORIZED"
        res.Message = "Unauthorized"

    case errors.Is(err, ErrForbidden):
        status = http.StatusForbidden
        res.ErrorType = "FORBIDDEN"
        res.Message = "Forbidden"

    case errors.Is(err, ErrRelatedData):
        status = http.StatusConflict
        res.ErrorType = "RELATED_DATA_NOT_FOUND"
        res.Message = "Related data not found"
    }

    HTTPResJSON(w, status, res)
}

func HTTPResValidationError(w http.ResponseWriter, err error) {
    HTTPResJSON(w, http.StatusBadRequest, ErrorResponse{
        ErrorType: "INVALID_INPUT",
        Message:   "Validation failed",
        Errors:    ValidationErrors(err),
    })
}