package domain

import "errors"

// Sentinel domain errors. Handlers translate them into HTTP status codes.
var (
	ErrNotFound          = errors.New("resource not found")
	ErrForbidden         = errors.New("forbidden")
	ErrUnauthorized      = errors.New("unauthorized")
	ErrEmailAlreadyTaken  = errors.New("email already taken")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrDuplicate          = errors.New("duplicate record")
	ErrAlreadyReserved   = errors.New("item already reserved")
	ErrValidation        = errors.New("validation failed")
)
