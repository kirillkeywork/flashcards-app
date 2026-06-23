package domain

import "errors"

var (
	ErrEmailBlank          = errors.New("email must not be blank")
	ErrEmailInvalid        = errors.New("email format is invalid")
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrRefreshTokenExpired = errors.New("refresh token expired")
	ErrRefreshTokenRevoked = errors.New("refresh token revoked")
)
