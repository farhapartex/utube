package domain

import "errors"

var (
	ErrEmailAlreadyExists     = errors.New("email already registered")
	ErrInvalidActivationToken = errors.New("activation link is invalid")
	ErrActivationTokenExpired = errors.New("activation link has expired")
	ErrUserNotFound           = errors.New("user not found")
	// ErrInvalidCredentials is shared by unknown email and wrong password so responses never reveal
	// which emails are registered.
	ErrInvalidCredentials  = errors.New("invalid email or password")
	ErrAccountNotActivated = errors.New("account is not activated, check your email for the activation link")
	ErrInvalidRefreshToken = errors.New("refresh token is invalid or expired")
	ErrRefreshTokenReused  = errors.New("refresh token was already used")
)
