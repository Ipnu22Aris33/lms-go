package shared

import "errors"

var (
	ErrNotFound      = errors.New("data not found")
	ErrAlreadyExists = errors.New("data already exists")
	ErrInvalidInput  = errors.New("invalid input")
	ErrUnauthorized  = errors.New("unauthorized")
	ErrForbidden     = errors.New("forbidden")
	ErrRelatedData   = errors.New("related data not found")
)
