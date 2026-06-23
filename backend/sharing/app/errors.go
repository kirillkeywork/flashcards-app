package app

import "errors"

var (
	// ErrLinkUnavailable is returned for both invalid and revoked tokens so the
	// caller cannot distinguish the two cases (AC-11b).
	ErrLinkUnavailable = errors.New("share link not found or no longer active")

	// ErrAlreadyRevoked is returned when a caller tries to revoke a link twice.
	ErrAlreadyRevoked = errors.New("share link is already revoked")

	// ErrSetNotOwned is returned when a set operation targets a set the caller does
	// not own; the same text as "not found" to hide existence (AC-14).
	ErrSetNotOwned = errors.New("set not found")
)
