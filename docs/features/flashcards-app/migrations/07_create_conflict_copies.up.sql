CREATE TABLE IF NOT EXISTS conflict_copies (
    id           UUID        NOT NULL DEFAULT gen_random_uuid(),
    card_id      UUID        NOT NULL,
    learner_id   UUID        NOT NULL,
    card_version BIGINT      NOT NULL,
    snapshot     JSONB       NOT NULL,
    purge_after  TIMESTAMPTZ NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT conflict_copies_pkey       PRIMARY KEY (id),
    CONSTRAINT conflict_copies_card_fk    FOREIGN KEY (card_id)    REFERENCES cards(id),
    CONSTRAINT conflict_copies_learner_fk FOREIGN KEY (learner_id) REFERENCES learners(id)
);

CREATE INDEX IF NOT EXISTS idx_conflict_copies_card_id     ON conflict_copies(card_id);
CREATE INDEX IF NOT EXISTS idx_conflict_copies_learner_id  ON conflict_copies(learner_id);
CREATE INDEX IF NOT EXISTS idx_conflict_copies_purge_after ON conflict_copies(purge_after);
