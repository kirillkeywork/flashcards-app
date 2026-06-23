package infra

import (
	"context"
	"database/sql"
	"errors"

	"github.com/flashcards-app/backend/accounts/domain"
	"github.com/google/uuid"
)

type LearnerRepository interface {
	Create(ctx context.Context, l domain.Learner) error
	FindByEmail(ctx context.Context, email string) (domain.Learner, error)
	FindByID(ctx context.Context, id uuid.UUID) (domain.Learner, error)
}

type pgLearnerRepo struct{ db *sql.DB }

func NewLearnerRepository(db *sql.DB) LearnerRepository {
	return &pgLearnerRepo{db: db}
}

func (r *pgLearnerRepo) Create(ctx context.Context, l domain.Learner) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO learners (email, password_hash, display_name)
		 VALUES ($1, $2, $3)
		 RETURNING id, created_at, updated_at`,
		l.Email, l.PasswordHash, l.DisplayName,
	)
	return err
}

func (r *pgLearnerRepo) FindByEmail(ctx context.Context, email string) (domain.Learner, error) {
	return r.scanLearner(r.db.QueryRowContext(ctx,
		`SELECT id, email, password_hash, display_name, created_at, updated_at
		 FROM learners WHERE email = $1`, email))
}

func (r *pgLearnerRepo) FindByID(ctx context.Context, id uuid.UUID) (domain.Learner, error) {
	return r.scanLearner(r.db.QueryRowContext(ctx,
		`SELECT id, email, password_hash, display_name, created_at, updated_at
		 FROM learners WHERE id = $1`, id))
}

func (r *pgLearnerRepo) scanLearner(row *sql.Row) (domain.Learner, error) {
	var l domain.Learner
	err := row.Scan(&l.ID, &l.Email, &l.PasswordHash, &l.DisplayName, &l.CreatedAt, &l.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Learner{}, domain.ErrEmailBlank // reuse sentinel; caller maps to 404
	}
	return l, err
}
