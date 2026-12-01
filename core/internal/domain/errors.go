package domain

import "errors"

var (
	ErrEmailAlreadyExists     = errors.New("email already registered")
	ErrInvalidActivationToken = errors.New("activation link is invalid")
	ErrActivationTokenExpired = errors.New("activation link has expired")
	ErrUserNotFound           = errors.New("user not found")
)
