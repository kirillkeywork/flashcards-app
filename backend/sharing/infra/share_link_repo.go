package infra

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/flashcards-app/backend/sharing/domain"
	"github.com/google/uuid"
)

var ErrShareLinkNotFound = errors.New("share link not found")

type ShareLinkRepository interface {
	Create(ctx context.Context, link domain.ShareLink) error
	FindByTokenHash(ctx context.Context, hash string) (domain.ShareLink, error)
	FindBySet(ctx context.Context, setID, ownerLearnerID uuid.UUID) ([]domain.ShareLink, error)
	Revoke(ctx context.Context, id, ownerLearnerID uuid.UUID) error
}

type pgShareLinkRepo struct{ db *sql.DB }

func NewShareLinkRepository(db *sql.DB) ShareLinkRepository { return &pgShareLinkRepo{db: db} }

func (r *pgShareLinkRepo) Create(ctx context.Context, link domain.ShareLink) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO share_links (set_id, owner_learner_id, token_hash, status)
		 VALUES ($1, $2, $3, 'active')`,
		link.SetID, link.OwnerLearnerID, link.TokenHash)
	return err
}

func (r *pgShareLinkRepo) FindByTokenHash(ctx context.Context, hash string) (domain.ShareLink, error) {
	var l domain.ShareLink
	err := r.db.QueryRowContext(ctx,
		`SELECT id, set_id, owner_learner_id, token_hash, status, revoked_at, created_at, updated_at
		 FROM share_links WHERE token_hash = $1`, hash,
	).Scan(&l.ID, &l.SetID, &l.OwnerLearnerID, &l.TokenHash, &l.Status, &l.RevokedAt, &l.CreatedAt, &l.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ShareLink{}, domain.ErrTokenNotFound
	}
	return l, err
}

func (r *pgShareLinkRepo) FindBySet(ctx context.Context, setID, ownerLearnerID uuid.UUID) ([]domain.ShareLink, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, set_id, owner_learner_id, token_hash, status, revoked_at, created_at, updated_at
		 FROM share_links WHERE set_id = $1 AND owner_learner_id = $2`, setID, ownerLearnerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var links []domain.ShareLink
	for rows.Next() {
		var l domain.ShareLink
		if err := rows.Scan(&l.ID, &l.SetID, &l.OwnerLearnerID, &l.TokenHash, &l.Status, &l.RevokedAt, &l.CreatedAt, &l.UpdatedAt); err != nil {
			return nil, err
		}
		links = append(links, l)
	}
	return links, rows.Err()
}

func (r *pgShareLinkRepo) Revoke(ctx context.Context, id, ownerLearnerID uuid.UUID) error {
	var currentStatus string
	err := r.db.QueryRowContext(ctx,
		`SELECT status FROM share_links WHERE id = $1 AND owner_learner_id = $2`, id, ownerLearnerID,
	).Scan(&currentStatus)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrShareLinkNotFound
	}
	if currentStatus == "revoked" {
		return domain.ErrAlreadyRevoked
	}
	_, err = r.db.ExecContext(ctx,
		`UPDATE share_links SET status = 'revoked', revoked_at = $1, updated_at = $1 WHERE id = $2`,
		time.Now().UTC(), id)
	return err
}
