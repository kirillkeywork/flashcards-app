package domain

import (
	"time"

	"github.com/google/uuid"
)

type RefreshToken struct {
	ID        uuid.UUID
	LearnerID uuid.UUID
	TokenHash string
	ExpiresAt time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}

// IsValid returns false if the token is past its expiry or has been revoked.
func (t RefreshToken) IsValid() bool {
	if time.Now().UTC().After(t.ExpiresAt) {
		return false
	}
	if t.RevokedAt != nil {
		return false
	}
	return true
}

// --- test fixtures (unexported through the _test suffix convention; exported via the domain package for test use) ---

// RefreshTokenActiveFixture returns a valid, non-expired, non-revoked token.
func RefreshTokenActiveFixture() RefreshToken {
	return RefreshToken{
		ID:        uuid.New(),
		LearnerID: uuid.New(),
		TokenHash: "somehash",
		ExpiresAt: time.Now().UTC().Add(24 * time.Hour),
		RevokedAt: nil,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
}

// RefreshTokenExpiredFixture returns a token whose ExpiresAt is in the past.
func RefreshTokenExpiredFixture() RefreshToken {
	t := RefreshTokenActiveFixture()
	past := time.Now().UTC().Add(-1 * time.Hour)
	t.ExpiresAt = past
	return t
}

// RefreshTokenRevokedFixture returns a token that has been revoked.
func RefreshTokenRevokedFixture() RefreshToken {
	t := RefreshTokenActiveFixture()
	now := time.Now().UTC()
	t.RevokedAt = &now
	return t
}
