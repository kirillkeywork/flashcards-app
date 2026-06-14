CREATE TABLE IF NOT EXISTS sets (
    id                 UUID         NOT NULL,
    learner_id         UUID         NOT NULL,
    name               VARCHAR(255) NOT NULL,
    version            BIGINT       NOT NULL DEFAULT 0,
    server_received_at TIMESTAMPTZ  NOT NULL DEFAULT now(),
    deleted_at         TIMESTAMPTZ,
    created_at         TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT sets_pkey       PRIMARY KEY (id),
    CONSTRAINT sets_learner_fk FOREIGN KEY (learner_id) REFERENCES learners(id)
);

CREATE INDEX IF NOT EXISTS idx_sets_learner_id ON sets(learner_id);
