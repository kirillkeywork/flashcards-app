package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

type Learner struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	DisplayName  string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// NewLearner validates the email and builds a Learner. The ID is left zero-valued
// so the DB DEFAULT gen_random_uuid() fires on insert (server-generated, per data-model.md).
func NewLearner(email, passwordHash string) (Learner, error) {
	if strings.TrimSpace(email) == "" {
		return Learner{}, ErrEmailBlank
	}
	if !isValidEmail(email) {
		return Learner{}, ErrEmailInvalid
	}
	now := time.Now().UTC()
	return Learner{
		Email:        email,
		PasswordHash: passwordHash,
		CreatedAt:    now,
		UpdatedAt:    now,
	}, nil
}

// isValidEmail is a minimal RFC 5322 check sufficient for the domain invariant.
func isValidEmail(email string) bool {
	at := strings.LastIndex(email, "@")
	if at <= 0 {
		return false
	}
	local := email[:at]
	domain := email[at+1:]
	return len(local) > 0 && len(domain) > 0 && strings.Contains(domain, ".")
}
