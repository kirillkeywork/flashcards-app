package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
)

type RefreshUseCase struct {
	Tokens      TokenStore
	TokenIssuer TokenIssuer
}

func (uc *RefreshUseCase) Execute(ctx context.Context, plainRefreshToken string) (AuthTokens, error) {
	sum := sha256.Sum256([]byte(plainRefreshToken))
	hash := hex.EncodeToString(sum[:])

	rt, err := uc.Tokens.FindByHash(ctx, hash)
	if err != nil || !rt.IsValid() {
		return AuthTokens{}, ErrTokenInvalid
	}
	access, err := uc.TokenIssuer.Issue(rt.LearnerID)
	if err != nil {
		return AuthTokens{}, err
	}
	return AuthTokens{AccessToken: access, RefreshToken: plainRefreshToken, LearnerID: rt.LearnerID}, nil
}
