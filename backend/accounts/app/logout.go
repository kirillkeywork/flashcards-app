package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
)

type LogoutUseCase struct{ Tokens TokenStore }

func (uc *LogoutUseCase) Execute(ctx context.Context, plainRefreshToken string) error {
	sum := sha256.Sum256([]byte(plainRefreshToken))
	hash := hex.EncodeToString(sum[:])
	return uc.Tokens.RevokeByHash(ctx, hash)
}
