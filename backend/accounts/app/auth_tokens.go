package app

import "github.com/google/uuid"

// AuthTokens is the value returned by register/login/refresh.
type AuthTokens struct {
	AccessToken  string
	RefreshToken string // plain token (never stored; caller hashes before persistence)
	LearnerID    uuid.UUID
}
