CREATE TABLE IF NOT EXISTS cards (
    id                 UUID        NOT NULL,
    set_id             UUID        NOT NULL,
    learner_id         UUID        NOT NULL,
    position           INT         NOT NULL DEFAULT 0,
    version            BIGINT      NOT NULL DEFAULT 0,
    server_received_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at         TIMESTAMPTZ,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT cards_pkey       PRIMARY KEY (id),
    CONSTRAINT cards_set_fk     FOREIGN KEY (set_id)     REFERENCES sets(id),
    CONSTRAINT cards_learner_fk FOREIGN KEY (learner_id) REFERENCES learners(id)
);

CREATE INDEX IF NOT EXISTS idx_cards_set_id     ON cards(set_id);
CREATE INDEX IF NOT EXISTS idx_cards_learner_id ON cards(learner_id);
