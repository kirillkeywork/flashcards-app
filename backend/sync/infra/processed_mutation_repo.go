package infra

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
)

type ProcessedMutationRepository interface {
	HasBeenProcessed(ctx context.Context, id uuid.UUID) (bool, error)
	MarkProcessed(ctx context.Context, id, learnerID uuid.UUID) error
}

type pgProcessedMutationRepo struct{ db *sql.DB }

func NewProcessedMutationRepository(db *sql.DB) ProcessedMutationRepository {
	return &pgProcessedMutationRepo{db: db}
}

func (r *pgProcessedMutationRepo) HasBeenProcessed(ctx context.Context, id uuid.UUID) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM processed_mutations WHERE id = $1)`, id,
	).Scan(&exists)
	return exists, err
}

func (r *pgProcessedMutationRepo) MarkProcessed(ctx context.Context, id, learnerID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO processed_mutations (id, learner_id) VALUES ($1, $2) ON CONFLICT (id) DO NOTHING`,
		id, learnerID)
	return err
}
