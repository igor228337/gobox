package apperr

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound         = errors.New("resource not found")
	ErrAlreadyExists    = errors.New("resource already exists")
	ErrUnauthorized     = errors.New("unauthorized")
	ErrForbidden        = errors.New("forbidden")
	ErrValidation       = errors.New("validation failed")
	ErrInternal         = errors.New("internal server error")
	ErrBadRequest       = errors.New("bad request")
	ErrConflict         = errors.New("conflict")
	ErrTimeout          = errors.New("request timeout")
	ErrServiceDown      = errors.New("service unavailable")
	ErrInvalidToken     = errors.New("invalid token")
	ErrExpiredToken     = errors.New("token expired")
	ErrMissingConfig    = errors.New("missing configuration")
	ErrDatabaseConn     = errors.New("database connection failed")
	ErrModuleNotFound   = errors.New("module not found")
	ErrModuleRegistered = errors.New("module already registered")
)

func Wrap(base error, msg string) error {
	return fmt.Errorf("%s: %w", msg, base)
}
