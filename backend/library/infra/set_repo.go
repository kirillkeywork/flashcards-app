package infra

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/flashcards-app/backend/library/domain"
	"github.com/google/uuid"
)

type SetRepository interface {
	Upsert(ctx context.Context, s domain.Set) error
	Tombstone(ctx context.Context, setID, learnerID uuid.UUID, version int64, serverReceivedAt time.Time) error
	FindByLearner(ctx context.Context, learnerID uuid.UUID, since *time.Time) ([]domain.Set, error)
	FindByID(ctx context.Context, id, learnerID uuid.UUID) (domain.Set, error)
	FindByIDAnyLearner(ctx context.Context, id uuid.UUID) (domain.Set, error)
}

type pgSetRepo struct{ db *sql.DB }

func NewSetRepository(db *sql.DB) SetRepository { return &pgSetRepo{db: db} }

func (r *pgSetRepo) Upsert(ctx context.Context, s domain.Set) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO sets (id, learner_id, name, version, server_received_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE
		  SET name = EXCLUDED.name,
		      version = EXCLUDED.version,
		      server_received_at = EXCLUDED.server_received_at,
		      updated_at = now()`,
		s.ID, s.LearnerID, s.Name, s.Version, s.ServerReceivedAt)
	return err
}

func (r *pgSetRepo) Tombstone(ctx context.Context, setID, learnerID uuid.UUID, version int64, serverReceivedAt time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE sets
		   SET deleted_at = now(), version = $3, server_received_at = $4, updated_at = now()
		 WHERE id = $1 AND learner_id = $2`,
		setID, learnerID, version, serverReceivedAt)
	return err
}

func (r *pgSetRepo) FindByLearner(ctx context.Context, learnerID uuid.UUID, since *time.Time) ([]domain.Set, error) {
	q := `SELECT id, learner_id, name, version, server_received_at, deleted_at, created_at, updated_at
		  FROM sets WHERE learner_id = $1`
	args := []any{learnerID}
	if since != nil {
		q += ` AND updated_at > $2`
		args = append(args, *since)
	}
	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var sets []domain.Set
	for rows.Next() {
		var s domain.Set
		if err := rows.Scan(&s.ID, &s.LearnerID, &s.Name, &s.Version, &s.ServerReceivedAt, &s.DeletedAt, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		sets = append(sets, s)
	}
	return sets, rows.Err()
}

func (r *pgSetRepo) FindByIDAnyLearner(ctx context.Context, id uuid.UUID) (domain.Set, error) {
	var s domain.Set
	err := r.db.QueryRowContext(ctx,
		`SELECT id, learner_id, name, version, server_received_at, deleted_at, created_at, updated_at
		 FROM sets WHERE id = $1`, id,
	).Scan(&s.ID, &s.LearnerID, &s.Name, &s.Version, &s.ServerReceivedAt, &s.DeletedAt, &s.CreatedAt, &s.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Set{}, domain.ErrSetNotFound
	}
	return s, err
}

func (r *pgSetRepo) FindByID(ctx context.Context, id, learnerID uuid.UUID) (domain.Set, error) {
	var s domain.Set
	err := r.db.QueryRowContext(ctx,
		`SELECT id, learner_id, name, version, server_received_at, deleted_at, created_at, updated_at
		 FROM sets WHERE id = $1 AND learner_id = $2`, id, learnerID,
	).Scan(&s.ID, &s.LearnerID, &s.Name, &s.Version, &s.ServerReceivedAt, &s.DeletedAt, &s.CreatedAt, &s.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Set{}, domain.ErrSetNotFound
	}
	return s, err
}
