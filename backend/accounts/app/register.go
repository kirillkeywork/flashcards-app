package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/flashcards-app/backend/accounts/domain"
	"github.com/google/uuid"
)

type RegisterUseCase struct {
	Learners     LearnerStore
	Tokens       TokenStore
	TokenIssuer  TokenIssuer
	RefreshTTL   time.Duration
}

func (uc *RegisterUseCase) Execute(ctx context.Context, email, password string) (AuthTokens, error) {
	hash, err := domain.HashPassword(password)
	if err != nil {
		return AuthTokens{}, err
	}
	l, err := domain.NewLearner(email, hash)
	if err != nil {
		return AuthTokens{}, err
	}
	if err := uc.Learners.Create(ctx, l); err != nil {
		if isDuplicateError(err) {
			return AuthTokens{}, ErrEmailAlreadyRegistered
		}
		return AuthTokens{}, err
	}
	created, err := uc.Learners.FindByEmail(ctx, email)
	if err != nil {
		return AuthTokens{}, err
	}
	return uc.issueTokenPair(ctx, created.ID)
}

func (uc *RegisterUseCase) issueTokenPair(ctx context.Context, learnerID uuid.UUID) (AuthTokens, error) {
	accessToken, err := uc.TokenIssuer.Issue(learnerID)
	if err != nil {
		return AuthTokens{}, err
	}
	plain := uuid.New().String()
	sum := sha256.Sum256([]byte(plain))
	tokenHash := hex.EncodeToString(sum[:])
	rt := domain.RefreshToken{
		LearnerID: learnerID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().UTC().Add(uc.RefreshTTL),
	}
	if err := uc.Tokens.Create(ctx, rt); err != nil {
		return AuthTokens{}, err
	}
	return AuthTokens{AccessToken: accessToken, RefreshToken: plain, LearnerID: learnerID}, nil
}

// isDuplicateError detects the Postgres unique-constraint violation (SQLSTATE 23505).
func isDuplicateError(err error) bool {
	return err != nil && (errors.Is(err, errDuplicate) || containsCode23505(err))
}

var errDuplicate = errors.New("duplicate")

func containsCode23505(err error) bool {
	if err == nil {
		return false
	}
	// pq error code check without importing pq directly (avoids circular import).
	type coder interface{ Code() string }
	var c coder
	if errors.As(err, &c) {
		return c.Code() == "23505"
	}
	return false
}
