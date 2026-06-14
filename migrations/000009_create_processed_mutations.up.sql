CREATE TABLE IF NOT EXISTS processed_mutations (
    id         UUID        NOT NULL,
    learner_id UUID        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT processed_mutations_pkey       PRIMARY KEY (id),
    CONSTRAINT processed_mutations_learner_fk FOREIGN KEY (learner_id) REFERENCES learners(id)
);

CREATE INDEX IF NOT EXISTS idx_processed_mutations_learner_id ON processed_mutations(learner_id);
