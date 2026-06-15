package domain

import "errors"

var (
	ErrTokenNotFound    = errors.New("share link not found") // used by T13 handlers to return 404 (AC-11b)
	ErrAlreadyRevoked   = errors.New("share link already revoked")
	ErrShareLinkRevoked = errors.New("share link has been revoked") // no distinction from not-found externally
	ErrShareLinkNotFound = errors.New("share link not found")       // returned by repos; mapped by app layer
)
