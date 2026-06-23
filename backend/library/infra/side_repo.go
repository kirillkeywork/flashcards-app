package infra

import (
	"context"
	"database/sql"
	"time"

	"github.com/flashcards-app/backend/library/domain"
	"github.com/google/uuid"
)

type SideRepository interface {
	UpsertBatch(ctx context.Context, sides []domain.Side) error
	FindByCard(ctx context.Context, cardID uuid.UUID) ([]domain.Side, error)
	FindByLearner(ctx context.Context, learnerID uuid.UUID, since *time.Time) ([]domain.Side, error)
}

type pgSideRepo struct{ db *sql.DB }

func NewSideRepository(db *sql.DB) SideRepository { return &pgSideRepo{db: db} }

func (r *pgSideRepo) UpsertBatch(ctx context.Context, sides []domain.Side) error {
	for _, s := range sides {
		_, err := r.db.ExecContext(ctx, `
			INSERT INTO sides (id, card_id, position, content)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (card_id, position) DO UPDATE
			  SET content = EXCLUDED.content, updated_at = now()`,
			s.ID, s.CardID, s.Position, s.Content)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *pgSideRepo) FindByCard(ctx context.Context, cardID uuid.UUID) ([]domain.Side, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, card_id, position, content, created_at, updated_at
		 FROM sides WHERE card_id = $1 ORDER BY position`, cardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scan(rows)
}

func (r *pgSideRepo) FindByLearner(ctx context.Context, learnerID uuid.UUID, since *time.Time) ([]domain.Side, error) {
	q := `SELECT s.id, s.card_id, s.position, s.content, s.created_at, s.updated_at
		  FROM sides s JOIN cards c ON c.id = s.card_id WHERE c.learner_id = $1`
	args := []any{learnerID}
	if since != nil {
		q += ` AND s.updated_at > $2`
		args = append(args, *since)
	}
	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scan(rows)
}

func (r *pgSideRepo) scan(rows *sql.Rows) ([]domain.Side, error) {
	var sides []domain.Side
	for rows.Next() {
		var s domain.Side
		if err := rows.Scan(&s.ID, &s.CardID, &s.Position, &s.Content, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		sides = append(sides, s)
	}
	return sides, rows.Err()
}
