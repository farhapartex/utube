package domain

import "errors"

var (
	ErrInvalidHandle = errors.New("handle must be 3 to 30 characters of lowercase letters, digits, dots or underscores, starting with a letter or digit")
	ErrHandleTaken   = errors.New("handle is already taken")
	// ErrChannelExists means the user already owns a channel; a user has one channel.
	ErrChannelExists = errors.New("you already have a channel")
	// ErrChannelConflict is a unique violation from the database, resolved by the service into
	// ErrHandleTaken or ErrChannelExists.
	ErrChannelConflict = errors.New("channel conflicts with an existing channel")
)
