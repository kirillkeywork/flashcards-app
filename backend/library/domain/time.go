package domain

import "time"

// NowUTC is a thin wrapper so tests can observe the call site; production code
// always returns time.Now().UTC().
func NowUTC() time.Time { return time.Now().UTC() }
