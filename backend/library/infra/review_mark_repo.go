package infra

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/flashcards-app/backend/library/domain"
	"github.com/google/uuid"
)

type ReviewMarkRepository interface {
	Append(ctx context.Context, m domain.ReviewMark) error
	FindLatestByLearnerCard(ctx context.Context, learnerID, cardID uuid.UUID) (domain.ReviewMark, error)
	FindByLearner(ctx context.Context, learnerID uuid.UUID, since *time.Time) ([]domain.ReviewMark, error)
}

type pgReviewMarkRepo struct{ db *sql.DB }

func NewReviewMarkRepository(db *sql.DB) ReviewMarkRepository { return &pgReviewMarkRepo{db: db} }

func (r *pgReviewMarkRepo) Append(ctx context.Context, m domain.ReviewMark) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO review_marks (id, learner_id, card_id, known)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (id) DO NOTHING`,
		m.ID, m.LearnerID, m.CardID, m.Known)
	return err
}

func (r *pgReviewMarkRepo) FindByLearner(ctx context.Context, learnerID uuid.UUID, since *time.Time) ([]domain.ReviewMark, error) {
	q := `SELECT id, learner_id, card_id, known, created_at, updated_at
		  FROM review_marks WHERE learner_id = $1`
	args := []any{learnerID}
	if since != nil {
		q += ` AND created_at > $2`
		args = append(args, *since)
	}
	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var marks []domain.ReviewMark
	for rows.Next() {
		var m domain.ReviewMark
		if err := rows.Scan(&m.ID, &m.LearnerID, &m.CardID, &m.Known, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, err
		}
		marks = append(marks, m)
	}
	return marks, rows.Err()
}

func (r *pgReviewMarkRepo) FindLatestByLearnerCard(ctx context.Context, learnerID, cardID uuid.UUID) (domain.ReviewMark, error) {
	var m domain.ReviewMark
	err := r.db.QueryRowContext(ctx,
		`SELECT id, learner_id, card_id, known, created_at, updated_at
		 FROM review_marks WHERE learner_id = $1 AND card_id = $2
		 ORDER BY created_at DESC LIMIT 1`, learnerID, cardID,
	).Scan(&m.ID, &m.LearnerID, &m.CardID, &m.Known, &m.CreatedAt, &m.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ReviewMark{}, nil
	}
	return m, err
}
