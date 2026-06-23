package infra

import (
	"context"
	"database/sql"
	"time"
)

// PgConflictCopyPurger removes conflict copies whose purge_after timestamp has passed.
type PgConflictCopyPurger struct{ db *sql.DB }

func NewPgConflictCopyPurger(db *sql.DB) *PgConflictCopyPurger {
	return &PgConflictCopyPurger{db: db}
}

func (p *PgConflictCopyPurger) PurgeExpiredConflictCopies(ctx context.Context) error {
	_, err := p.db.ExecContext(ctx,
		`DELETE FROM conflict_copies WHERE purge_after < $1`, time.Now().UTC())
	return err
}
