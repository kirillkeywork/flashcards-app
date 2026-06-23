package infra

import (
	"context"
	"database/sql"
	"time"
)

// PgTombstonePurger removes soft-deleted sets and cards that are past the recovery window.
type PgTombstonePurger struct{ db *sql.DB }

func NewPgTombstonePurger(db *sql.DB) *PgTombstonePurger {
	return &PgTombstonePurger{db: db}
}

func (p *PgTombstonePurger) PurgeTombstones(ctx context.Context, deletedBefore time.Time) error {
	_, err := p.db.ExecContext(ctx,
		`DELETE FROM cards WHERE deleted_at IS NOT NULL AND deleted_at < $1`, deletedBefore)
	if err != nil {
		return err
	}
	_, err = p.db.ExecContext(ctx,
		`DELETE FROM sets WHERE deleted_at IS NOT NULL AND deleted_at < $1`, deletedBefore)
	return err
}
