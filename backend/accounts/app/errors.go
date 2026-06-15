package app

import "errors"

var (
	ErrEmailAlreadyRegistered = errors.New("email already registered")
	ErrInvalidCredentials     = errors.New("invalid credentials") // used for both wrong email and wrong password (no existence signal)
	ErrTokenInvalid           = errors.New("token is invalid or expired")
)
