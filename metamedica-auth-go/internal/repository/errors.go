package repository

import "errors"

var (
	ErrTokenNotFound   = errors.New("token not found")
	ErrConsentNotFound = errors.New("consent not found")
)
