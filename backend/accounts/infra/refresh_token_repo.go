package infra

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/flashcards-app/backend/accounts/domain"
	"github.com/google/uuid"
)

type RefreshTokenRepository interface {
	Create(ctx context.Context, t domain.RefreshToken) error
	FindByHash(ctx context.Context, hash string) (domain.RefreshToken, error)
	RevokeByHash(ctx context.Context, hash string) error
	RevokeAllForLearner(ctx context.Context, learnerID uuid.UUID) error
}

type pgRefreshTokenRepo struct{ db *sql.DB }

func NewRefreshTokenRepository(db *sql.DB) RefreshTokenRepository {
	return &pgRefreshTokenRepo{db: db}
}

func (r *pgRefreshTokenRepo) Create(ctx context.Context, t domain.RefreshToken) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO refresh_tokens (learner_id, token_hash, expires_at)
		 VALUES ($1, $2, $3)`,
		t.LearnerID, t.TokenHash, t.ExpiresAt,
	)
	return err
}

func (r *pgRefreshTokenRepo) FindByHash(ctx context.Context, hash string) (domain.RefreshToken, error) {
	var t domain.RefreshToken
	err := r.db.QueryRowContext(ctx,
		`SELECT id, learner_id, token_hash, expires_at, revoked_at, created_at, updated_at
		 FROM refresh_tokens WHERE token_hash = $1`, hash,
	).Scan(&t.ID, &t.LearnerID, &t.TokenHash, &t.ExpiresAt, &t.RevokedAt, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.RefreshToken{}, domain.ErrRefreshTokenExpired
	}
	return t, err
}

func (r *pgRefreshTokenRepo) RevokeByHash(ctx context.Context, hash string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE refresh_tokens SET revoked_at = $1, updated_at = $1 WHERE token_hash = $2`,
		time.Now().UTC(), hash,
	)
	return err
}

func (r *pgRefreshTokenRepo) RevokeAllForLearner(ctx context.Context, learnerID uuid.UUID) error {
	now := time.Now().UTC()
	_, err := r.db.ExecContext(ctx,
		`UPDATE refresh_tokens SET revoked_at = $1, updated_at = $1
		 WHERE learner_id = $2 AND revoked_at IS NULL`,
		now, learnerID,
	)
	return err
}
