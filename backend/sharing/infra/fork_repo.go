package infra

import (
	"context"
	"database/sql"
	"time"

	libdomain "github.com/flashcards-app/backend/library/domain"
	"github.com/flashcards-app/backend/sharing/domain"
	"github.com/google/uuid"
)

type ForkRepository struct{ db *sql.DB }

func NewForkRepository(db *sql.DB) *ForkRepository { return &ForkRepository{db: db} }

// Execute performs a transactional deep-copy of the source Set + Cards + Sides
// into the recipient's account using the server-assigned IDs from spec.
func (r *ForkRepository) Execute(ctx context.Context, spec domain.ForkSpec, sourceSetID uuid.UUID, sourceLearnerID uuid.UUID) (libdomain.Set, []libdomain.Card, []libdomain.Side, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return libdomain.Set{}, nil, nil, err
	}
	defer tx.Rollback() //nolint:errcheck

	now := time.Now().UTC()

	// Fetch source set
	var srcSet libdomain.Set
	err = tx.QueryRowContext(ctx,
		`SELECT name FROM sets WHERE id = $1 AND learner_id = $2 AND deleted_at IS NULL`,
		sourceSetID, sourceLearnerID,
	).Scan(&srcSet.Name)
	if err != nil {
		return libdomain.Set{}, nil, nil, err
	}

	// Insert forked set
	newSet := libdomain.Set{
		ID: spec.NewSetID, LearnerID: spec.RecipientID, Name: srcSet.Name,
		Version: 0, ServerReceivedAt: now, CreatedAt: now, UpdatedAt: now,
	}
	if _, err = tx.ExecContext(ctx,
		`INSERT INTO sets (id, learner_id, name, version, server_received_at) VALUES ($1, $2, $3, $4, $5)`,
		newSet.ID, newSet.LearnerID, newSet.Name, newSet.Version, newSet.ServerReceivedAt,
	); err != nil {
		return libdomain.Set{}, nil, nil, err
	}

	// Fetch + fork cards and sides
	rows, err := tx.QueryContext(ctx,
		`SELECT c.id, c.position, s.id as side_id, s.position as side_pos, s.content
		 FROM cards c JOIN sides s ON s.card_id = c.id
		 WHERE c.set_id = $1 AND c.learner_id = $2 AND c.deleted_at IS NULL
		 ORDER BY c.position, s.position`, sourceSetID, sourceLearnerID)
	if err != nil {
		return libdomain.Set{}, nil, nil, err
	}
	defer rows.Close()

	cardMap := make(map[uuid.UUID]libdomain.Card)
	var allSides []libdomain.Side

	for rows.Next() {
		var srcCardID uuid.UUID
		var cardPos int
		var srcSideID uuid.UUID
		var sidePos int
		var content string
		if err := rows.Scan(&srcCardID, &cardPos, &srcSideID, &sidePos, &content); err != nil {
			return libdomain.Set{}, nil, nil, err
		}
		newCardID, ok := spec.CardIDMap[srcCardID]
		if !ok {
			newCardID = uuid.New()
			spec.CardIDMap[srcCardID] = newCardID
		}
		if _, exists := cardMap[newCardID]; !exists {
			card := libdomain.Card{
				ID: newCardID, SetID: spec.NewSetID, LearnerID: spec.RecipientID,
				Position: cardPos, Version: 0, ServerReceivedAt: now, CreatedAt: now, UpdatedAt: now,
			}
			if _, err = tx.ExecContext(ctx,
				`INSERT INTO cards (id, set_id, learner_id, position, version, server_received_at) VALUES ($1, $2, $3, $4, $5, $6)`,
				card.ID, card.SetID, card.LearnerID, card.Position, card.Version, card.ServerReceivedAt,
			); err != nil {
				return libdomain.Set{}, nil, nil, err
			}
			cardMap[newCardID] = card
		}
		side := libdomain.Side{ID: uuid.New(), CardID: newCardID, Position: sidePos, Content: content, CreatedAt: now, UpdatedAt: now}
		if _, err = tx.ExecContext(ctx,
			`INSERT INTO sides (id, card_id, position, content) VALUES ($1, $2, $3, $4)`,
			side.ID, side.CardID, side.Position, side.Content,
		); err != nil {
			return libdomain.Set{}, nil, nil, err
		}
		allSides = append(allSides, side)
	}
	if err := rows.Err(); err != nil {
		return libdomain.Set{}, nil, nil, err
	}

	if err := tx.Commit(); err != nil {
		return libdomain.Set{}, nil, nil, err
	}

	cards := make([]libdomain.Card, 0, len(cardMap))
	for _, c := range cardMap {
		cards = append(cards, c)
	}
	return newSet, cards, allSides, nil
}
