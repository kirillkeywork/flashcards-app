package app

import (
	"context"

	"github.com/flashcards-app/backend/accounts/domain"
	"github.com/google/uuid"
)

// LearnerStore is the repo interface the app layer depends on.
type LearnerStore interface {
	Create(ctx context.Context, l domain.Learner) error
	FindByEmail(ctx context.Context, email string) (domain.Learner, error)
	FindByID(ctx context.Context, id uuid.UUID) (domain.Learner, error)
}

// TokenStore is the repo interface for refresh tokens.
type TokenStore interface {
	Create(ctx context.Context, t domain.RefreshToken) error
	FindByHash(ctx context.Context, hash string) (domain.RefreshToken, error)
	RevokeByHash(ctx context.Context, hash string) error
	RevokeAllForLearner(ctx context.Context, learnerID uuid.UUID) error
}

// TokenIssuer generates JWT access tokens.
type TokenIssuer interface {
	Issue(learnerID uuid.UUID) (string, error)
}
