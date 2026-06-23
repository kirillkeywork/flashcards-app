package infra

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/flashcards-app/backend/library/domain"
	"github.com/google/uuid"
)

type CardRepository interface {
	Upsert(ctx context.Context, c domain.Card) error
	Tombstone(ctx context.Context, cardID, learnerID uuid.UUID, version int64, serverReceivedAt time.Time) error
	FindBySet(ctx context.Context, setID, learnerID uuid.UUID) ([]domain.Card, error)
	FindByLearner(ctx context.Context, learnerID uuid.UUID, since *time.Time) ([]domain.Card, error)
	FindByID(ctx context.Context, id, learnerID uuid.UUID) (domain.Card, error)
}

type pgCardRepo struct{ db *sql.DB }

func NewCardRepository(db *sql.DB) CardRepository { return &pgCardRepo{db: db} }

func (r *pgCardRepo) Upsert(ctx context.Context, c domain.Card) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO cards (id, set_id, learner_id, position, version, server_received_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (id) DO UPDATE
		  SET position = EXCLUDED.position,
		      version = EXCLUDED.version,
		      server_received_at = EXCLUDED.server_received_at,
		      updated_at = now()`,
		c.ID, c.SetID, c.LearnerID, c.Position, c.Version, c.ServerReceivedAt)
	return err
}

func (r *pgCardRepo) Tombstone(ctx context.Context, cardID, learnerID uuid.UUID, version int64, serverReceivedAt time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE cards
		   SET deleted_at = now(), version = $3, server_received_at = $4, updated_at = now()
		 WHERE id = $1 AND learner_id = $2`,
		cardID, learnerID, version, serverReceivedAt)
	return err
}

func (r *pgCardRepo) FindBySet(ctx context.Context, setID, learnerID uuid.UUID) ([]domain.Card, error) {
	return r.scan(r.db.QueryContext(ctx,
		`SELECT id, set_id, learner_id, position, version, server_received_at, deleted_at, created_at, updated_at
		 FROM cards WHERE set_id = $1 AND learner_id = $2 ORDER BY position, created_at`, setID, learnerID))
}

func (r *pgCardRepo) FindByLearner(ctx context.Context, learnerID uuid.UUID, since *time.Time) ([]domain.Card, error) {
	q := `SELECT id, set_id, learner_id, position, version, server_received_at, deleted_at, created_at, updated_at
		  FROM cards WHERE learner_id = $1`
	args := []any{learnerID}
	if since != nil {
		q += ` AND updated_at > $2`
		args = append(args, *since)
	}
	return r.scan(r.db.QueryContext(ctx, q, args...))
}

func (r *pgCardRepo) FindByID(ctx context.Context, id, learnerID uuid.UUID) (domain.Card, error) {
	var c domain.Card
	err := r.db.QueryRowContext(ctx,
		`SELECT id, set_id, learner_id, position, version, server_received_at, deleted_at, created_at, updated_at
		 FROM cards WHERE id = $1 AND learner_id = $2`, id, learnerID,
	).Scan(&c.ID, &c.SetID, &c.LearnerID, &c.Position, &c.Version, &c.ServerReceivedAt, &c.DeletedAt, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Card{}, domain.ErrCardNotFound
	}
	return c, err
}

func (r *pgCardRepo) scan(rows *sql.Rows, err error) ([]domain.Card, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cards []domain.Card
	for rows.Next() {
		var c domain.Card
		if err := rows.Scan(&c.ID, &c.SetID, &c.LearnerID, &c.Position, &c.Version, &c.ServerReceivedAt, &c.DeletedAt, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		cards = append(cards, c)
	}
	return cards, rows.Err()
}
