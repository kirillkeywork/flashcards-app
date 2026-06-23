package app

import (
	"context"

	"github.com/flashcards-app/backend/accounts/domain"
)

type LoginUseCase struct {
	Learners    LearnerStore
	Tokens      TokenStore
	TokenIssuer TokenIssuer
	Register    *RegisterUseCase // shared token-pair issuance helper
}

func (uc *LoginUseCase) Execute(ctx context.Context, email, password string) (AuthTokens, error) {
	l, err := uc.Learners.FindByEmail(ctx, email)
	if err != nil {
		// Translate any "not found" into generic credentials error (no existence signal).
		return AuthTokens{}, ErrInvalidCredentials
	}
	if err := domain.CheckPassword(password, l.PasswordHash); err != nil {
		return AuthTokens{}, ErrInvalidCredentials
	}
	return uc.Register.issueTokenPair(ctx, l.ID)
}
