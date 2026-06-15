package infra

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/flashcards-app/backend/sync/domain"
	"github.com/google/uuid"
)

type ConflictCopyRepository interface {
	Create(ctx context.Context, c domain.ConflictCopy) error
	FindByCard(ctx context.Context, cardID uuid.UUID) ([]domain.ConflictCopy, error)
	FindByLearner(ctx context.Context, learnerID uuid.UUID) ([]domain.ConflictCopy, error)
	DeleteExpired(ctx context.Context, before time.Time) (int64, error)
}

type pgConflictCopyRepo struct{ db *sql.DB }

func NewConflictCopyRepository(db *sql.DB) ConflictCopyRepository {
	return &pgConflictCopyRepo{db: db}
}

func (r *pgConflictCopyRepo) Create(ctx context.Context, c domain.ConflictCopy) error {
	snap, err := json.Marshal(c.Snapshot)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx,
		`INSERT INTO conflict_copies (card_id, learner_id, card_version, snapshot, purge_after)
		 VALUES ($1, $2, $3, $4, $5)`,
		c.CardID, c.LearnerID, c.CardVersion, snap, c.PurgeAfter)
	return err
}

func (r *pgConflictCopyRepo) FindByCard(ctx context.Context, cardID uuid.UUID) ([]domain.ConflictCopy, error) {
	return r.scan(r.db.QueryContext(ctx,
		`SELECT id, card_id, learner_id, card_version, snapshot, purge_after, created_at, updated_at
		 FROM conflict_copies WHERE card_id = $1`, cardID))
}

func (r *pgConflictCopyRepo) FindByLearner(ctx context.Context, learnerID uuid.UUID) ([]domain.ConflictCopy, error) {
	return r.scan(r.db.QueryContext(ctx,
		`SELECT id, card_id, learner_id, card_version, snapshot, purge_after, created_at, updated_at
		 FROM conflict_copies WHERE learner_id = $1`, learnerID))
}

func (r *pgConflictCopyRepo) DeleteExpired(ctx context.Context, before time.Time) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM conflict_copies WHERE purge_after < $1`, before)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (r *pgConflictCopyRepo) scan(rows *sql.Rows, err error) ([]domain.ConflictCopy, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var copies []domain.ConflictCopy
	for rows.Next() {
		var c domain.ConflictCopy
		var snapJSON []byte
		if err := rows.Scan(&c.ID, &c.CardID, &c.LearnerID, &c.CardVersion, &snapJSON, &c.PurgeAfter, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(snapJSON, &c.Snapshot); err != nil {
			return nil, err
		}
		copies = append(copies, c)
	}
	return copies, rows.Err()
}
