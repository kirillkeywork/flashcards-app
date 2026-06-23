package app

import "errors"

// ErrNotOwned is returned when a mutation targets a resource that does not
// belong to the authenticated learner. It has the same external shape as
// "not found" to avoid leaking existence information (AC-14).
var ErrNotOwned = errors.New("resource not found")
